using System;
using HarmonyLib;
public class Plugin {
  // what stays the same: inherited, generic, nested, and from outside the game
  public void Fine(Moth m) {
    m.Hit(m.health); m.Destroy(2); m.label = "x"; m.Dust++;
    m.pool.items.Clear(); m.pool.Take(1); m.pool.Grid();
    new Moth.Wings().span = 2f;
  }
#if OLD
  public void Broken(Moth m) { m.Flutter(); m.Glide(3); m.lantern = ""; new Candle().Light(); }
#endif
}
[HarmonyPatch(typeof(Moth))]
class OnClass {
  [HarmonyPatch("Dust", MethodType.Getter)] static void A() {}
  [HarmonyPatch("Hit", MethodType.Normal)] static void B() {}
  [HarmonyPatch("Recoil")] static void C() {}
  [HarmonyPatch(MethodType.Constructor)] static void D() {}
}
[HarmonyPatch(typeof(Creature), "Hit", new Type[] { typeof(int) })] class Whole { static void Prefix() {} }
[HarmonyPatch(typeof(Creature))] [HarmonyPatch("Recoil")] class Split { static void Prefix() {} }
#if OLD
[HarmonyPatch(typeof(Moth), "Hover")] class Gone { static void Prefix() {} }
[HarmonyPatch(typeof(Moth))] class GoneToo { [HarmonyPatch("Sleep")] static void Prefix() {} [HarmonyPatch("Dim", MethodType.Setter)] static void Postfix() {} }
#endif
