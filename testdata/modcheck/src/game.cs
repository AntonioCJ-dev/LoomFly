using System.Collections.Generic;
using Engine;
public class Creature : Behaviour {
  public int health;
  public virtual void Hit(int damage) {}
  protected void Recoil() {}
}
public class Moth : Creature {
  public class Wings { public float span; }
  public int Dust { get; set; }
  public Pool<Moth> pool = new Pool<Moth>();
#if OLD
  public string lantern;
  public void Flutter() {}
  public void Glide(int speed) {}
#else
  public void Flutter(bool fast) {}
  public void Glide(float speed) {}
#endif
}
public class Pool<T> { public List<T> items = new List<T>(); public T Take(int n) { return default(T); } public T[,] Grid() { return null; } }
#if OLD
public class Candle { public void Light() {} }
#endif
namespace Modding { public class ModHooks {} }
