public struct Range { public float a; }
public class Lamp {
  public float oilLeft; public float reach; public int glow; public int size; private int hidden;
  public string wick; public int Flame { get; set; }
  public void Light(int power) {} public void Snuff() {} public void Awake2() {}
  public static Lamp Find(string name) { return null; }
}
public class OldMoth { public void Fly() {} }
public class LampPost { }
