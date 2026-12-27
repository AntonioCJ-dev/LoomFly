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
        internal static ConfigEntry<float> EnemyHealth;
        private Harmony harmony;

        private void Awake()
        {
            Log = Logger;
            // It goes to BepInEx/config, and can be changed from Loomfly's Mod settings.
            EnemyHealth = Config.Bind("General", "EnemyHealth", 2f, new ConfigDescription("Health of the enemies: 1 is as always, 2 is double", new AcceptableValueRange<float>(0.1f, 10f)));
            harmony = new Harmony(Id);
            harmony.PatchAll(typeof(Plugin).Assembly);
        }

        private void OnDestroy()
        {
            harmony?.UnpatchSelf();
        }
    }

    // Enemies and bosses have a HealthManager. This runs right after the game has prepared it.
    // Three underscores before a name give a private field: initHp is the health it gets back when it comes again.
    [HarmonyPatch(typeof(HealthManager), "Awake")]
    internal static class MoreHealth
    {
        private static void Postfix(HealthManager __instance, ref int ___initHp)
        {
            if (__instance.hp <= 0) return;
            int before = __instance.hp;
            __instance.hp = Mathf.Max(1, Mathf.RoundToInt(before * Plugin.EnemyHealth.Value));
            ___initHp = __instance.hp;
            Plugin.Log.LogInfo($"{__instance.name}: {before} -> {__instance.hp}");
        }
    }
}
