using System.Collections.Generic;
using Modding;
using UnityEngine;

namespace __ID__
{
    // What the player can change. The Modding API keeps it in a file, next to the saves.
    public class Settings
    {
        public int DamageTaken = 2; // the place in Names and Amounts
    }

    // ITogglableMod lets the player turn it off from the game's menu, and IMenuMod gives it a menu of its own.
    public class __ID__ : Mod, ITogglableMod, IMenuMod, IGlobalSettings<Settings>
    {
        private static readonly string[] Names = { "None", "As always", "Double", "Triple" };
        private static readonly float[] Amounts = { 0f, 1f, 2f, 3f };
        private Settings settings = new Settings();

        public __ID__() : base("__TITLE__") { }

        public override string GetVersion() => GetType().Assembly.GetName().Version.ToString();

        public override void Initialize()
        {
            ModHooks.AfterTakeDamageHook += OnHit; // the hooks of the Modding API: write "ModHooks." to see them all
        }

        // When it is turned off: undo what Initialize did.
        public void Unload()
        {
            ModHooks.AfterTakeDamageHook -= OnHit;
        }

        // The game takes from the health what this gives back.
        private int OnHit(int hazardType, int damageAmount)
        {
            if (damageAmount <= 0) return damageAmount;
            int now = Mathf.CeilToInt(damageAmount * Amounts[Mathf.Clamp(settings.DamageTaken, 0, Amounts.Length - 1)]);
            Log($"A hit of {damageAmount} is now of {now}");
            return now;
        }

        public void OnLoadGlobal(Settings s) => settings = s;
        public Settings OnSaveGlobal() => settings;

        public bool ToggleButtonInsideMenu => true;

        public List<IMenuMod.MenuEntry> GetMenuData(IMenuMod.MenuEntry? toggle)
        {
            var menu = new List<IMenuMod.MenuEntry>();
            if (toggle != null) menu.Add(toggle.Value);
            menu.Add(new IMenuMod.MenuEntry("Damage taken", Names, "How much each hit takes", i => settings.DamageTaken = i, () => settings.DamageTaken));
            return menu;
        }
    }
}
