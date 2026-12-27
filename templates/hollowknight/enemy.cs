using System.Collections.Generic;
using Modding;
using UnityEngine;

namespace __ID__
{
    // What the player can change. The Modding API keeps it in a file, next to the saves.
    public class Settings
    {
        public int EnemyHealth = 2; // the place in Names and Amounts
    }

    // ITogglableMod lets the player turn it off from the game's menu, and IMenuMod gives it a menu of its own.
    public class __ID__ : Mod, ITogglableMod, IMenuMod, IGlobalSettings<Settings>
    {
        private static readonly string[] Names = { "Half", "As always", "Double", "Triple" };
        private static readonly float[] Amounts = { 0.5f, 1f, 2f, 3f };
        private Settings settings = new Settings();

        public __ID__() : base("__TITLE__") { }

        public override string GetVersion() => GetType().Assembly.GetName().Version.ToString();

        public override void Initialize()
        {
            ModHooks.OnEnableEnemyHook += OnEnemy; // each time that an enemy or a boss appears
        }

        // When it is turned off: undo what Initialize did.
        public void Unload()
        {
            ModHooks.OnEnableEnemyHook -= OnEnemy;
        }

        // It gives back whether it is dead already. That isn't for this mod to change.
        private bool OnEnemy(GameObject enemy, bool isAlreadyDead)
        {
            HealthManager health = enemy.GetComponent<HealthManager>();
            if (isAlreadyDead || health == null || enemy.GetComponent<Changed>() != null) return isAlreadyDead;
            enemy.AddComponent<Changed>(); // the same enemy can appear again
            int before = health.hp;
            health.hp = Mathf.Max(1, Mathf.RoundToInt(before * Amounts[Mathf.Clamp(settings.EnemyHealth, 0, Amounts.Length - 1)]));
            Log($"{enemy.name}: {before} -> {health.hp}");
            return isAlreadyDead;
        }

        private class Changed : MonoBehaviour { }

        public void OnLoadGlobal(Settings s) => settings = s;
        public Settings OnSaveGlobal() => settings;

        public bool ToggleButtonInsideMenu => true;

        public List<IMenuMod.MenuEntry> GetMenuData(IMenuMod.MenuEntry? toggle)
        {
            var menu = new List<IMenuMod.MenuEntry>();
            if (toggle != null) menu.Add(toggle.Value);
            menu.Add(new IMenuMod.MenuEntry("Enemies' health", Names, "For the ones that appear from now on", i => settings.EnemyHealth = i, () => settings.EnemyHealth));
            return menu;
        }
    }
}
