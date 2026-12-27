using Modding;
using UnityEngine;

namespace __ID__
{
    // What the player can change. The Modding API keeps it in a file, next to the saves.
    public class Settings
    {
        public KeyCode Heal = KeyCode.F8;
    }

    // ITogglableMod lets the player turn it off from the game's menu.
    public class __ID__ : Mod, ITogglableMod, IGlobalSettings<Settings>
    {
        private Settings settings = new Settings();

        public __ID__() : base("__TITLE__") { }

        public override string GetVersion() => GetType().Assembly.GetName().Version.ToString();

        public override void Initialize()
        {
            ModHooks.HeroUpdateHook += OnFrame; // on every frame, while there is a hero
        }

        // When it is turned off: undo what Initialize did.
        public void Unload()
        {
            ModHooks.HeroUpdateHook -= OnFrame;
        }

        private void OnFrame()
        {
            if (!Input.GetKeyDown(settings.Heal) || GameManager.instance.IsGamePaused()) return;
            HeroController.instance.MaxHealth();
            HeroController.instance.AddMPCharge(99); // the soul
            Log("Healed");
        }

        public void OnLoadGlobal(Settings s) => settings = s;
        public Settings OnSaveGlobal() => settings;
    }
}
