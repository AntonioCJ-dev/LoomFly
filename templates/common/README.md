# __TITLE__

__TEXT__

## Building it

1. Install the [.NET SDK](https://dotnet.microsoft.com/download).
2. Run `dotnet build` in this folder, or press **Build** in Loomfly.

`Game.props` says where the game is on this computer. If you got this project from someone else, make that file with this inside:

```xml
<Project>
  <PropertyGroup>
    <GamePath>the game's folder</GamePath>
    <ManagedPath>the game's folder/__DATA__/Managed</ManagedPath>
  </PropertyGroup>
</Project>
```
