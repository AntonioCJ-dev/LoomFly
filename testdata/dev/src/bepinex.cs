namespace BepInEx {
  public class BepInPlugin : System.Attribute { public BepInPlugin(string guid, string name, string version) {} }
  [System.AttributeUsage(System.AttributeTargets.Class, AllowMultiple = true)]
  public class BepInDependency : System.Attribute {
    public enum DependencyFlags { HardDependency = 1, SoftDependency = 2 }
    public BepInDependency(string guid, DependencyFlags flags = DependencyFlags.HardDependency) {}
    public BepInDependency(string guid, string minVersion) {}
  }
  public class BaseUnityPlugin {}
}
