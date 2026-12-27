public struct Range { public float a; }
public class Lamp {
  public float oilTimeLeft; public Range reach; private float glow; public int LampSize { get { return 1; } } private int hidden; private float _oil;
  private string _wick; public string GetWick() { return _wick; }
  public int GetFlame(bool now) { return 0; }
  public void Light(int power, bool slowly = false) {} public void Polish() {}
  public static Lamp FindLamp(string name) { return null; }
}
public class NewMoth { public void Fly() {} }
public class LampPost { }
