using BepInEx;

namespace __ID__
{
    [BepInPlugin(Id, Name, Version)]
    public class Plugin : BaseUnityPlugin
    {
        public const string Id = "__GUID__"; // don't change it once published: settings are kept by it
        public const string Name = "__TITLE__";
        public const string Version = "0.1.0";

        // When the game starts.
        private void Awake()
        {
            Logger.LogInfo("It works!");
        }

        // Undo here what the mod has changed.
        private void OnDestroy()
        {
        }
    }
}
