#!/bin/sh
# Builds the small assemblies that modcheck_test.go reads. They only imitate the shape of a game and its mods.
# Needs Mono's compiler (mcs).
set -e
cd "$(dirname "$0")"
t=$(mktemp -d)
mcs -nologo -t:library -out:$t/Engine.dll engine.cs
mcs -nologo -t:library -out:$t/0Harmony.dll harmony.cs
mkdir $t/old && cp $t/Engine.dll ../Managed/
mcs -nologo -t:library -d:OLD -r:$t/Engine.dll -out:$t/old/Assembly-CSharp.dll game.cs
mcs -nologo -t:library -r:$t/Engine.dll -out:../Managed/Assembly-CSharp.dll game.cs
mcs -nologo -t:library -d:OLD -r:$t/Engine.dll -r:$t/0Harmony.dll -r:$t/old/Assembly-CSharp.dll -out:../for-old-game.dll mod.cs
mcs -nologo -t:library -r:$t/Engine.dll -r:$t/0Harmony.dll -r:../Managed/Assembly-CSharp.dll -out:../for-this-game.dll mod.cs
