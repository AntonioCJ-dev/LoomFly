using Modding;

namespace __ID__
{
    public class __ID__ : Mod
    {
        public __ID__() : base("__TITLE__") { }

        public override string GetVersion() => GetType().Assembly.GetName().Version.ToString();

        // When the game starts.
        public override void Initialize()
        {
            Log("It works!");
        }
    }
}
