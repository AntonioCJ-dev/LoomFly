using BepInEx;
using BepInEx.Configuration;
using BepInEx.Logging;
using HarmonyLib;
using UnityEngine;

namespace __ID__
{
    [BepInPlugin(Id, Name, Version)]
    public class Plugin : BaseUnityPlugin
    {
        public const string Id = "__GUID__"; // don't change it once published: settings are kept by it
        public const string Name = "__TITLE__";
        public const string Version = "0.1.0";

        internal static ManualLogSource Log;
        internal static ConfigEntry<float> DamageTaken;
        private Harmony harmony;

        private void Awake()
        {
            Log = Logger;
            // It goes to BepInEx/config, and can be changed from Loomfly's Mod settings.
            DamageTaken = Config.Bind("General", "DamageTaken", 2f, new ConfigDescription("How much each hit takes: 0 is nothing, 1 is as always, 2 is double", new AcceptableValueRange<float>(0f, 5f)));
            harmony = new Harmony(Id);
            harmony.PatchAll(typeof(Plugin).Assembly);
        }

        private void OnDestroy()
        {
            harmony?.UnpatchSelf();
        }
    }

    // This runs right before the game's HeroController.TakeDamage. With "ref", what it receives can be changed.
    // The names have to be the ones that the game's method has.
    [HarmonyPatch(typeof(HeroController), nameof(HeroController.TakeDamage))]
    internal static class OtherDamage
    {
        private static void Prefix(ref int damageAmount)
        {
            if (damageAmount <= 0) return;
            int before = damageAmount;
            damageAmount = Mathf.CeilToInt(before * Plugin.DamageTaken.Value);
            Plugin.Log.LogInfo($"A hit of {before} is now of {damageAmount}");
        }
    }
}
