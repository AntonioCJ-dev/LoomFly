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

        private ConfigEntry<int> size;
        private GUIStyle style;

        private void Awake()
        {
            size = Config.Bind("General", "TextSize", 24, new ConfigDescription("Of the text on the screen", new AcceptableValueRange<int>(10, 80)));
        }

        // Unity draws here what is over the game. It can run several times in each frame: only draw in it.
        private void OnGUI()
        {
            HeroController hero = HeroController.SilentInstance; // null in the menu
            if (hero == null) return;
            if (style == null) style = new GUIStyle(GUI.skin.label);
            style.fontSize = size.Value;

            PlayerData data = hero.playerData;
            string text = $"{GameManager.instance.GetSceneNameString()}\nHealth {data.health}/{data.maxHealth}\nSilk {data.silk}/{data.silkMax}\nRosaries {data.geo}";
            Rect place = new Rect(20, Screen.height * 0.4f, 600, 400);
            style.normal.textColor = Color.black; // a shadow, to be read over anything
            GUI.Label(new Rect(place.x + 2, place.y + 2, place.width, place.height), text, style);
            style.normal.textColor = Color.white;
            GUI.Label(place, text, style);
        }
    }
}
