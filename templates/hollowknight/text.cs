using Modding;
using UnityEngine;

namespace __ID__
{
    // ITogglableMod lets the player turn it off from the game's menu.
    public class __ID__ : Mod, ITogglableMod
    {
        private GameObject screen;

        public __ID__() : base("__TITLE__") { }

        public override string GetVersion() => GetType().Assembly.GetName().Version.ToString();

        public override void Initialize()
        {
            screen = new GameObject("__ID__");
            Object.DontDestroyOnLoad(screen); // it goes on when the room changes
            screen.AddComponent<TextOnScreen>();
        }

        // When it is turned off: undo what Initialize did.
        public void Unload()
        {
            Object.Destroy(screen);
        }
    }

    internal class TextOnScreen : MonoBehaviour
    {
        private GUIStyle style;

        // Unity draws here what is over the game. It can run several times in each frame: only draw in it.
        private void OnGUI()
        {
            HeroController hero = HeroController.SilentInstance; // null in the menu
            if (hero == null) return;
            if (style == null) style = new GUIStyle(GUI.skin.label) { fontSize = 24 };

            PlayerData data = PlayerData.instance;
            string text = $"{GameManager.instance.GetSceneNameString()}\nHealth {data.health}/{data.maxHealth}\nGeo {data.geo}";
            Rect place = new Rect(20, Screen.height * 0.4f, 600, 400);
            style.normal.textColor = Color.black; // a shadow, to be read over anything
            GUI.Label(new Rect(place.x + 2, place.y + 2, place.width, place.height), text, style);
            style.normal.textColor = Color.white;
            GUI.Label(place, text, style);
        }
    }
}
