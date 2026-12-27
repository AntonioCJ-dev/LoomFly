#!/bin/sh
# A pretend game before and after an update, and a mod made for the first one. All of our own.
cd "$(dirname "$0")"
mcs -target:library -out:Assembly-CSharp.dll old.cs && mcs -target:library -r:Assembly-CSharp.dll -out:../Mod.dll mod.cs
mcs -target:library -out:../Assembly-CSharp.dll new.cs; rm -f Assembly-CSharp.dll
