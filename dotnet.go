package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
)

// A small reader of .NET assemblies (ECMA-335): enough to know what a mod uses from the game, and what the game
// has. Nothing is run.

type clr struct {
	b         []byte
	strs      []byte
	blob      []byte
	rows      [64]int
	at        [64]int // where each table starts
	size      [64]int // of a row
	strW      int
	guidW     int
	blobW     int
	name      string
	typeNames []string // of TypeDef, 1-based
}

var errNotNet = errors.New("not a .NET assembly")

const (
	tModule, tTypeRef, tTypeDef, tField, tMethod     = 0x00, 0x01, 0x02, 0x04, 0x06
	tMemberRef, tCustomAttribute, tTypeSpec          = 0x0A, 0x0C, 0x1B
	tAssembly, tAssemblyRef, tExportedType, tNested  = 0x20, 0x23, 0x27, 0x29
	tModuleRef, tFile, tMethodSpec                   = 0x1A, 0x26, 0x2B
	tProperty, tParam, tEvent, tInterface, tDeclSec  = 0x17, 0x08, 0x14, 0x09, 0x0E
	tStandAloneSig, tManifestResource, tGenericParam = 0x11, 0x28, 0x2A
	tGenericConstraint                               = 0x2C
)

// Columns: 2 and 4 are plain numbers; s, g and b are heaps; t<nn> is an index; the rest are coded indexes.
var clrSchema = map[int]string{
	0x00: "2 s g g g", 0x01: "RS s s", 0x02: "4 s s TDR t04 t06", 0x03: "t04", 0x04: "2 s b", 0x05: "t06",
	0x06: "4 2 2 s b t08", 0x07: "t08", 0x08: "2 2 s", 0x09: "t02 TDR", 0x0A: "MRP s b", 0x0B: "2 HC b",
	0x0C: "HCA CAT b", 0x0D: "HFM b", 0x0E: "2 HDS b", 0x0F: "2 4 t02", 0x10: "4 t04", 0x11: "b", 0x12: "t02 t14",
	0x13: "t14", 0x14: "2 s TDR", 0x15: "t02 t17", 0x16: "t17", 0x17: "2 s b", 0x18: "2 t06 HS", 0x19: "t02 MDR MDR",
	0x1A: "s", 0x1B: "b", 0x1C: "2 MF s t1a", 0x1D: "4 t04", 0x1E: "4 4", 0x1F: "4", 0x20: "4 2 2 2 2 4 b s s",
	0x21: "4", 0x22: "4 4 4", 0x23: "2 2 2 2 4 b s s b", 0x24: "4 t23", 0x25: "4 4 4 t23", 0x26: "4 s b",
	0x27: "4 4 s s IMP", 0x28: "4 4 s IMP", 0x29: "t02 t02", 0x2A: "2 2 TMD s", 0x2B: "MDR b", 0x2C: "t2a TDR",
}

var clrCoded = map[string]struct {
	bits   int
	tables []int
}{
	"TDR": {2, []int{0x02, 0x01, 0x1B}}, "HC": {2, []int{0x04, 0x08, 0x17}},
	"HCA": {5, []int{0x06, 0x04, 0x01, 0x02, 0x08, 0x09, 0x0A, 0x00, 0x0E, 0x17, 0x14, 0x11, 0x1A, 0x1B, 0x20, 0x23, 0x26, 0x27, 0x28, 0x2A, 0x2C, 0x2B}},
	"HFM": {1, []int{0x04, 0x08}}, "HDS": {2, []int{0x02, 0x06, 0x20}}, "MRP": {3, []int{0x02, 0x01, 0x1A, 0x06, 0x1B}},
	"HS": {1, []int{0x14, 0x17}}, "MDR": {1, []int{0x06, 0x0A}}, "MF": {1, []int{0x04, 0x06}},
	"IMP": {2, []int{0x26, 0x23, 0x27}}, "CAT": {3, []int{-1, -1, 0x06, 0x0A, -1}},
	"RS": {2, []int{0x00, 0x1A, 0x23, 0x01}}, "TMD": {1, []int{0x02, 0x06}},
}

func openCLR(b []byte) (c *clr, err error) {
	defer func() {
		if recover() != nil { // cut short or not what it says to be
			c, err = nil, errNotNet
		}
	}()
	u16, u32 := binary.LittleEndian.Uint16, binary.LittleEndian.Uint32
	if len(b) < 0x100 || string(b[:2]) != "MZ" {
		return nil, errNotNet
	}
	pe := int(u32(b[0x3c:]))
	if string(b[pe:pe+4]) != "PE\x00\x00" {
		return nil, errNotNet
	}
	sections, opt := int(u16(b[pe+6:])), pe+24
	dirs := opt + 96
	if u16(b[opt:]) == 0x20b {
		dirs = opt + 112
	}
	secs := opt + int(u16(b[pe+20:]))
	off := func(rva uint32) int {
		for i := 0; i < sections; i++ {
			s := b[secs+40*i:]
			va, n, raw := u32(s[12:]), max(u32(s[8:]), u32(s[16:])), u32(s[20:])
			if rva >= va && rva < va+n {
				return int(rva - va + raw)
			}
		}
		panic("rva")
	}
	cli := u32(b[dirs+14*8:])
	if cli == 0 {
		return nil, errNotNet
	}
	md := off(u32(b[off(cli)+8:]))
	if u32(b[md:]) != 0x424A5342 {
		return nil, errNotNet
	}
	c = &clr{b: b, strW: 2, guidW: 2, blobW: 2}
	p := md + 16 + int(u32(b[md+12:]))
	n := int(u16(b[p+2:]))
	p += 4
	tables := 0
	for i := 0; i < n; i++ {
		o, sz := md+int(u32(b[p:])), int(u32(b[p+4:]))
		e := p + 8
		for b[e] != 0 {
			e++
		}
		switch string(b[p+8 : e]) {
		case "#~", "#-":
			tables = o
		case "#Strings":
			c.strs = b[o : o+sz]
		case "#Blob":
			c.blob = b[o : o+sz]
		}
		p = p + 8 + (e-p-8+4)&^3
	}
	if tables == 0 {
		return nil, errNotNet
	}
	heaps := b[tables+6]
	if heaps&1 != 0 {
		c.strW = 4
	}
	if heaps&2 != 0 {
		c.guidW = 4
	}
	if heaps&4 != 0 {
		c.blobW = 4
	}
	valid := binary.LittleEndian.Uint64(b[tables+8:])
	p = tables + 24
	for i := 0; i < 64; i++ {
		if valid&(1<<i) != 0 {
			c.rows[i] = int(u32(b[p:]))
			p += 4
		}
	}
	for i := 0; i < 64; i++ {
		if c.rows[i] == 0 {
			continue
		}
		sch, ok := clrSchema[i]
		if !ok {
			return nil, errNotNet
		}
		for _, col := range strings.Fields(sch) {
			c.size[i] += c.width(col)
		}
		c.at[i] = p
		p += c.size[i] * c.rows[i]
	}
	if p > len(b) {
		return nil, errNotNet
	}
	if c.rows[tAssembly] > 0 {
		c.name = c.str(c.row(tAssembly, 1)[7])
	}
	c.nameTypes()
	return c, nil
}

func (c *clr) width(col string) int {
	switch col[0] {
	case '2':
		return 2
	case '4':
		return 4
	case 's':
		return c.strW
	case 'g':
		return c.guidW
	case 'b':
		return c.blobW
	case 't':
		var t int
		_, _ = fmt.Sscanf(col[1:], "%x", &t)
		if c.rows[t] >= 1<<16 {
			return 4
		}
		return 2
	}
	k := clrCoded[col]
	for _, t := range k.tables {
		if t >= 0 && c.rows[t] >= 1<<(16-k.bits) {
			return 4
		}
	}
	return 2
}

var clrCols = func() map[int][]string {
	m := map[int][]string{}
	for t, s := range clrSchema {
		m[t] = strings.Fields(s)
	}
	return m
}()

// row reads a row of a table, 1-based.
func (c *clr) row(t, i int) []int {
	if i < 1 || i > c.rows[t] {
		panic("row")
	}
	p := c.at[t] + (i-1)*c.size[t]
	out := make([]int, 0, 9)
	for _, col := range clrCols[t] {
		if w := c.width(col); w == 2 {
			out = append(out, int(binary.LittleEndian.Uint16(c.b[p:])))
			p += 2
		} else {
			out = append(out, int(binary.LittleEndian.Uint32(c.b[p:])))
			p += 4
		}
	}
	return out
}

func (c *clr) str(i int) string {
	e := i
	for c.strs[e] != 0 {
		e++
	}
	return string(c.strs[i:e])
}

func (c *clr) bytes(i int) []byte {
	n, r := clrLen(c.blob[i:])
	return r[:n]
}

// clrLen reads a compressed number.
func clrLen(b []byte) (int, []byte) {
	switch {
	case b[0]&0x80 == 0:
		return int(b[0]), b[1:]
	case b[0]&0xC0 == 0x80:
		return int(b[0]&0x3f)<<8 | int(b[1]), b[2:]
	}
	return int(b[0]&0x1f)<<24 | int(b[1])<<16 | int(b[2])<<8 | int(b[3]), b[4:]
}

func coded(kind string, v int) (table, row int) {
	k := clrCoded[kind]
	t := v & (1<<k.bits - 1)
	if t >= len(k.tables) {
		return -1, 0
	}
	return k.tables[t], v >> k.bits
}

func joinNS(ns, n string) string {
	if ns == "" {
		return n
	}
	return ns + "." + n
}

func (c *clr) nameTypes() {
	outer := map[int]int{}
	for i := 1; i <= c.rows[tNested]; i++ {
		r := c.row(tNested, i)
		outer[r[0]] = r[1]
	}
	c.typeNames = make([]string, c.rows[tTypeDef]+1)
	var name func(i, deep int) string
	name = func(i, deep int) string {
		r := c.row(tTypeDef, i)
		n := joinNS(c.str(r[2]), c.str(r[1]))
		if o := outer[i]; o != 0 && deep < 20 {
			return name(o, deep+1) + "/" + n
		}
		return n
	}
	for i := 1; i <= c.rows[tTypeDef]; i++ {
		c.typeNames[i] = name(i, 0)
	}
}

// typeRef gives the assembly and the full name of a TypeRef.
func (c *clr) typeRef(i int) (asm, name string) {
	r := c.row(tTypeRef, i)
	n := joinNS(c.str(r[2]), c.str(r[1]))
	switch t, o := coded("RS", r[0]); t {
	case tTypeRef:
		a, out := c.typeRef(o)
		return a, out + "/" + n
	case tAssemblyRef:
		return c.str(c.row(tAssemblyRef, o)[6]), n
	}
	return c.name, n
}

// uses says whether anything in the assembly needs a TypeRef: members, code, signatures or other types. When in
// doubt it does (the code and the signatures are only searched for its number).
func (c *clr) uses(i int) bool {
	for j := 1; j <= c.rows[tMemberRef]; j++ {
		if t, x := coded("MRP", c.row(tMemberRef, j)[0]); t == tTypeRef && x == i {
			return true
		}
	}
	for j := 1; j <= c.rows[tTypeRef]; j++ {
		if t, x := coded("RS", c.row(tTypeRef, j)[0]); t == tTypeRef && x == i {
			return true
		}
	}
	for _, in := range []struct{ table, col int }{{tTypeDef, 3}, {tInterface, 1}, {tGenericConstraint, 1}, {tEvent, 2}} {
		for j := 1; j <= c.rows[in.table]; j++ {
			if t, x := coded("TDR", c.row(in.table, j)[in.col]); t == tTypeRef && x == i {
				return true
			}
		}
	}
	if bytes.Contains(c.b, []byte{byte(i), byte(i >> 8), byte(i >> 16), tTypeRef}) {
		return true
	}
	n, short := i<<2|1, []byte{}
	switch {
	case n < 0x80:
		short = []byte{byte(n)}
	case n < 0x4000:
		short = []byte{byte(n>>8) | 0x80, byte(n)}
	default:
		short = []byte{byte(n>>24) | 0xC0, byte(n >> 16), byte(n >> 8), byte(n)}
	}
	return bytes.Contains(c.blob, append([]byte{0x11}, short...)) || bytes.Contains(c.blob, append([]byte{0x12}, short...))
}

// typeOf is for a TypeDefOrRef: for a generic instance, its generic type.
func (c *clr) typeOf(v int) (asm, name string) {
	switch t, i := coded("TDR", v); t {
	case tTypeDef:
		return c.name, c.typeNames[i]
	case tTypeRef:
		return c.typeRef(i)
	case tTypeSpec:
		return c.typeSpec(i)
	}
	return "", ""
}

func (c *clr) typeSpec(i int) (asm, name string) {
	s := c.bytes(c.row(tTypeSpec, i)[0])
	if len(s) > 2 && s[0] == 0x15 { // GENERICINST
		v, _ := clrLen(s[2:])
		return c.typeOf(v)
	}
	return "", ""
}

var clrPrim = map[byte]string{1: "void", 2: "bool", 3: "char", 4: "i1", 5: "u1", 6: "i2", 7: "u2", 8: "i4", 9: "u4", 10: "i8", 11: "u8", 12: "r4", 13: "r8", 14: "string", 0x16: "typedref", 0x18: "i", 0x19: "u", 0x1c: "object"}

// sigType writes a type of a signature so that it can be compared between assemblies.
func (c *clr) sigType(s []byte) (string, []byte) {
	k := s[0]
	s = s[1:]
	if p, ok := clrPrim[k]; ok {
		return p, s
	}
	switch k {
	case 0x0f, 0x10, 0x1d, 0x45: // pointer, by reference, array, pinned
		t, r := c.sigType(s)
		return t + map[byte]string{0x0f: "*", 0x10: "&", 0x1d: "[]", 0x45: ""}[k], r
	case 0x11, 0x12:
		v, r := clrLen(s)
		_, n := c.typeOf(v)
		return n, r
	case 0x13, 0x1e:
		v, r := clrLen(s)
		return map[byte]string{0x13: "!", 0x1e: "!!"}[k] + fmt.Sprint(v), r
	case 0x14: // ARRAY
		t, r := c.sigType(s)
		rank, r := clrLen(r)
		n, r := clrLen(r)
		for ; n > 0; n-- {
			_, r = clrLen(r)
		}
		n, r = clrLen(r)
		for ; n > 0; n-- {
			_, r = clrLen(r)
		}
		return t + "[" + fmt.Sprint(rank) + "]", r
	case 0x15:
		v, r := clrLen(s[1:])
		_, n := c.typeOf(v)
		cnt, r := clrLen(r)
		args := []string{}
		for ; cnt > 0; cnt-- {
			var a string
			a, r = c.sigType(r)
			args = append(args, a)
		}
		return n + "<" + strings.Join(args, ",") + ">", r
	case 0x1b:
		m, r := c.sigMethod(s)
		return "fn" + m, r
	case 0x1f, 0x20: // modifiers don't matter here
		_, r := clrLen(s)
		return c.sigType(r)
	}
	panic("signature")
}

func (c *clr) sigMethod(s []byte) (string, []byte) {
	conv := s[0]
	s = s[1:]
	gen := 0
	if conv&0x10 != 0 {
		gen, s = clrLen(s)
	}
	n, s := clrLen(s)
	ret, s := c.sigType(s)
	args := []string{}
	for ; n > 0; n-- {
		if s[0] == 0x41 { // varargs
			s = s[1:]
		}
		var a string
		a, s = c.sigType(s)
		args = append(args, a)
	}
	st := ""
	if conv&0x20 == 0 {
		st = "static "
	}
	g := ""
	if gen > 0 {
		g = fmt.Sprintf("`%d", gen)
	}
	return st + g + "(" + strings.Join(args, ",") + ")" + ret, s
}

// sig is the text of a member's signature; fields begin with ":".
func (c *clr) sig(i int) string {
	s := c.bytes(i)
	if s[0]&0x0f == 6 {
		t, _ := c.sigType(s[1:])
		return ":" + t
	}
	m, _ := c.sigMethod(s)
	return m
}
