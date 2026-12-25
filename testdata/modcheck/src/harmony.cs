using System;
namespace HarmonyLib {
  public enum MethodType { Normal, Getter, Setter, Constructor }
  [AttributeUsage(AttributeTargets.All, AllowMultiple = true)]
  public class HarmonyPatch : Attribute {
    public HarmonyPatch() {}
    public HarmonyPatch(Type t) {}
    public HarmonyPatch(string m) {}
    public HarmonyPatch(string m, MethodType k) {}
    public HarmonyPatch(Type t, string m) {}
    public HarmonyPatch(Type t, string m, params Type[] args) {}
    public HarmonyPatch(MethodType k) {}
  }
}
