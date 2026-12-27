[assembly: System.Reflection.AssemblyVersion("9.8.7.6")]
namespace Lantern.Tools {
  [BepInEx.BepInPlugin("org.example.lantern", "Lantern Tools", "1.4.0")]
  [BepInEx.BepInDependency("org.other.lib")]
  [BepInEx.BepInDependency("org.nice.extra", BepInEx.BepInDependency.DependencyFlags.SoftDependency)]
  public class Plugin : BepInEx.BaseUnityPlugin { void Awake() { new Microsoft.CodeAnalysis.Embedded(); } }
}
namespace Microsoft.CodeAnalysis { class Embedded {} }  // what compilers add
