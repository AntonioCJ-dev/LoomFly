using BepInEx;
using BepInEx.Configuration;
using UnityEngine;

namespace __ID__
{
    [BepInPlugin(Id, Name, Version)]
    public class Plugin : BaseUnityPlugin
    {
        public const string Id = "__GUID__"; // don't change it once published: settings are kept by it
        public const string Name = "__TITLE__";
        public const string Version = "0.1.0";

        private ConfigEntry<KeyboardShortcut> key;

        private void Awake()
        {
            // The player can choose another one, also from Loomfly's Mod settings.
            key = Config.Bind("Keys", "Heal", new KeyboardShortcut(KeyCode.F8), "Fills the health and the silk");
        }

        // On every frame.
        private void Update()
        {
            if (!key.Value.IsDown()) return;
            HeroController hero = HeroController.SilentInstance; // null in the menu
            if (hero == null || GameManager.instance.IsGamePaused()) return;
            hero.RefillHealthToMax();
            hero.RefillSilkToMax();
            Logger.LogInfo("Healed");
        }
    }
}
