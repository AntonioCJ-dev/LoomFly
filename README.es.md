<p align="center">
  <img src="web/icon.svg" width="96" height="96" alt="Icono de Loomfly">
</p>

<h1 align="center">Loomfly</h1>

<p align="center">
  Gestor de mods para <b>Hollow Knight: Silksong</b>, al estilo de Lumafly.<br>
  Explora e instala mods de Thunderstore con un clic; las dependencias, los perfiles y las actualizaciones se gestionan solos.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Descargar para Windows</b></a> ·
  <a href="README.md">English</a>
</p>

![Loomfly con el tema Vacío](docs/screenshot-void.jpg)

## Funciones

- **Todos los mods de Silksong en Thunderstore**: búsqueda, categorías, orden, destacados y una ficha con la descripción, los cambios, todas las versiones y las dependencias en ambos sentidos.
- **Instalación en un clic** con resolución de dependencias. BepInEx (el cargador de mods) se instala solo con el primer mod.
- **Activar y desactivar mods sin desinstalarlos.** Al activar un mod se activa lo que necesita; al desactivarlo o quitarlo, avisa si otros dependen de él.
- **Actualizaciones** de los mods y de BepInEx, una a una o todas a la vez, y limpieza de dependencias sin usar.
- **Instalar desde archivo**: arrastra un `.zip` o `.dll` (por ejemplo de Nexus Mods) a la ventana.
- **Perfiles** para cambiar entre grupos de mods. Se comparten con un código que también funciona en **r2modman** y **Gale**, o como archivo `.r2z`.
- **Modo vanilla**: juega sin mods sin desinstalar nada.
- **Editor de configuración** de los `.cfg` de BepInEx con interruptores, desplegables y deslizadores (o como texto). Guarda una copia antes de escribir.
- **Registros** de BepInEx y de Unity en directo, con filtros de avisos y errores.
- **Botón «Install with Mod Manager»** de la web de Thunderstore (opcional).
- **Dos temas y dos estilos**: *Seda* (claro) y *Vacío* (oscuro), cada uno en uno de cinco estilos —*Flor* (por defecto), *Abismo*, *Aguja*, *Encaje* y *Corsario*— con su propia decoración y controles, y transición animada. Los efectos de ambiente se pueden desactivar en PC lentos.
- **10 idiomas**: los mismos en los que salió Silksong.
- **Cualquier pantalla**: desde ventanas de 640×400 hasta 4K y ultrapanorámicas 21:9 / 32:9. Recuerda el tamaño y la posición de la ventana.

## Instalación

1. Descarga `Loomfly.exe` de la [última versión](../../releases/latest). Es un único archivo portable, sin instalador.
2. Ábrelo. Loomfly busca el juego en Steam, GOG y la aplicación de Xbox; si no lo encuentra, elige `Hollow Knight Silksong.exe`.
3. Instala un mod y pulsa **Jugar**.

**Requisitos:** Windows 10 u 11 con [Microsoft Edge WebView2](https://developer.microsoft.com/microsoft-edge/webview2/) (viene con Windows; si faltara, Loomfly se abre en el navegador).

**«Windows protegió su PC»:** el ejecutable no está firmado, así que SmartScreen puede avisar la primera vez: pulsa *Más información → Ejecutar de todas formas*. Cada versión la compila GitHub Actions a partir del código de este repositorio y se publica con su suma SHA-256.

### Dónde guarda las cosas

| Qué | Dónde |
|---|---|
| Mods | `<juego>\BepInEx\plugins\<Autor-Mod>\` (igual que r2modman y Gale) |
| Mods desactivados | `<juego>\BepInEx\loomfly_disabled\` |
| Registro de mods instalados | `<juego>\BepInEx\loomfly-state.json` |
| Ajustes, perfiles y caché de descargas | `%APPDATA%\Loomfly\` |

Para dejar el juego limpio: **Ajustes → Zona peligrosa → Quitar todo el modding**. Las partidas y los perfiles no se tocan.

## Compilar, traducir y publicar versiones

Las instrucciones completas están en el [README en inglés](README.md#building-from-source). En resumen:

- **Compilar:** Go 1.26 o posterior y los tres comandos de la sección *Building from source*. Funciona desde Windows, Linux o macOS.
- **Publicar una versión:** `git tag v1.0.0` y `git push origin v1.0.0`. GitHub compila `Loomfly.exe` y crea la versión automáticamente.
- **Traducir:** los textos están en `web/locales/` y `i18n_backend.go`; `node scripts/check-i18n.js` comprueba que no falte nada.

## Licencia

Loomfly se publica con la [licencia MIT](LICENSE). Incluye componentes de terceros con sus propias licencias; consulta [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

*Hollow Knight* y *Hollow Knight: Silksong* son marcas de Team Cherry. Loomfly es una herramienta no oficial hecha por fans, sin relación con Team Cherry ni con Thunderstore.
