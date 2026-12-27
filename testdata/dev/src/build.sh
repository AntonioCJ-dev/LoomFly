#!/bin/sh
# Test assemblies of our own: nothing of the games or the loaders is in them.
cd "$(dirname "$0")"
mcs -target:library -out:BepInEx.dll bepinex.cs && mcs -target:library -r:BepInEx.dll -out:../LanternTools.dll plugin.cs
mcs -target:library -out:Assembly-CSharp.dll modding.cs && mcs -target:library -r:Assembly-CSharp.dll -out:../MothKnight.dll hkmod.cs
rm -f BepInEx.dll Assembly-CSharp.dll
