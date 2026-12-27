<p align="center">
  <img src="web/icon.svg" width="96" height="96" alt="Icono de Loomfly">
</p>

<h1 align="center">Loomfly</h1>

<p align="center">
  Gestor de mods para <b>Hollow Knight</b> y <b>Hollow Knight: Silksong</b>. Dos juegos, un solo cargador.<br>
  Explora e instala mods con un clic; las dependencias, los perfiles y las actualizaciones se gestionan solos.
</p>

<p align="center">
  <a href="../../releases/latest"><b>Descargar</b></a> (Windows, macOS, Linux) ·
  <a href="README.md">English</a>
</p>

| Claro | Oscuro |
|---|---|
| ![Loomfly en claro](docs/browse-light.webp) | ![Loomfly en oscuro](docs/browse-dark.webp) |

## Funciones

- **Dos juegos en un solo sitio**: los mods de *Hollow Knight: Silksong* de Thunderstore (con BepInEx) y los de *Hollow Knight* de la lista ModLinks de la comunidad (con el Modding API). Se cambia de juego desde la barra lateral y cada uno guarda sus mods, perfiles y ajustes.
- **Todos los mods**: búsqueda, categorías, orden, destacados y una ficha con la descripción, los cambios, las versiones y las dependencias en ambos sentidos.
- **Instalación en un clic** con resolución de dependencias. El cargador de mods (BepInEx o el Modding API) se instala solo con el primer mod.
- **Activar y desactivar mods sin desinstalarlos.** Al activar un mod se activa lo que necesita; al desactivarlo o quitarlo, avisa si otros dependen de él.
- **Actualizaciones** de los mods y del cargador, una a una o todas a la vez, y limpieza de dependencias sin usar.
- **Ver qué cambia una actualización** antes de instalarla, y qué hay nuevo en el catálogo desde tu última visita.
- **Instalar desde archivo**: arrastra un `.zip` o `.dll` (por ejemplo de Nexus Mods) a la ventana.
- **Perfiles** para cambiar entre grupos de mods. Se comparten con un código (en Silksong también funciona en **r2modman** y **Gale**) o como archivo `.r2z`.
- **Perfiles con sus propias partidas y su configuración de mods**, si quieres: prueba un modo de jefes sin tocar tu partida principal. Tus partidas de siempre [no se mueven nunca](#cómo-guarda-un-perfil-sus-propias-partidas), así que la nube de Steam solo ve esas.
- **Revisión antes de jugar**: Loomfly avisa si a un mod le falta algo que necesita, y lo arregla, si está hecho para otra versión del juego, o si el juego se ha actualizado.
- **Qué ha cambiado**: una lista de todo lo que has instalado, actualizado, quitado o activado, para dejar tus mods como estaban en cualquier momento.
- **Modo vanilla**: juega sin mods sin desinstalar nada.
- **Editor de configuración** de los `.cfg` y `.json` de los mods con interruptores, desplegables y deslizadores (o como texto). Guarda una copia antes de escribir.
- **Registros** del cargador y de Unity en directo, con filtros de avisos y errores.
- **Con mando y en la Steam Deck**: todas las páginas se pueden usar con un mando, y Loomfly se prepara solo para el Modo Juego de Steam ([cómo](#steam-deck)).
- **Herramientas para autores de mods**: empieza un mod desde una plantilla, para cualquiera de los dos juegos, o enlaza el proyecto que tengas. Compílalo desde Loomfly y cada compilación entra en el juego. Un botón lo arranca, o lo reinicia, y ves solo la parte del registro que es de tu mod, con sus excepciones y lo que le falte. Cuando esté listo, Loomfly prepara el zip que pide Thunderstore (o la entrada que pide ModLinks), te deja probarlo como lo tendría un usuario nuevo y, tras una actualización del juego, te dice qué usa tu mod que ya no está y qué puede haber en su lugar. Se activan en Ajustes.
- **Avisar al autor**: cuando un mod falla, el informe con el error y las versiones ya está escrito. Tú solo dices qué estabas haciendo.
- **Colecciones para empezar**: practicar jefes, randomizer, debug y multijugador, para los dos juegos. Elige los mods que quieras de cada una y Loomfly crea un perfil con ellos.
- **Los mismos mods que un amigo**: pega su código, mira qué cambia, e iguala tus mods o crea un perfil aparte.
- **Mods que esperan una actualización**: cuando un mod que puede fallar tiene versión nueva, Loomfly la examina por dentro y te dice si es para tu juego.
- **¿Este mod es anterior al juego?** Loomfly averigua de cuándo es tu versión del juego, y un icono en cada mod dice si es posterior, si es posterior a *Sea of Sorrow*, o si es anterior y puede que no funcione como se espera.
- **¿Qué mod está fallando?** Loomfly lee los registros de la última partida, dice qué mod hay detrás de cada error y te deja desactivarlo. Si los registros no lo dicen, lo busca desactivando la mitad de los mods cada vez.
- **Copias de tus partidas** antes de cada partida con mods, con una lista para volver a cualquiera.
- **Volver a la versión anterior de un mod** y fijarla para que no se actualice.
- **Los mods puestos a mano** se pueden añadir a Loomfly sin mover ningún archivo.
- **Pedir ayuda** con un botón: copia tus versiones, tus mods y qué ha fallado, sin nada que diga quién eres.
- **Las teclas de los mods**, juntas: qué tecla usa cada uno, cuáles chocan, y cambiarlas.
- **Accesos directos, opciones de arranque y tiempo de juego** de cada perfil, y mods favoritos. Duplica un perfil para probar cosas en la copia.
- **Se actualiza cuando tú quieras**: Loomfly avisa de la versión nueva y, con un botón, la comprueba, la instala y se reinicia. Si no arranca, vuelve la anterior. En macOS el botón abre la página de descarga.
- **Nueve temas, en claro y en oscuro**: *Aguja* (por defecto), *Abismo*, *Navegante*, *Eclipse*, *Pesadilla*, *Crisálida*, *Rosario*, *Alma de acero* y *Flor*, cada uno con su propia decoración, controles y barras de desplazamiento, y transición animada. Los efectos de ambiente se pueden desactivar en PC lentos.
- **10 idiomas**: los mismos en los que salió Silksong.
- **Windows, macOS y Linux**, con las versiones de Steam, GOG y Xbox de los juegos, y también Proton, Heroic y Lutris en Linux.
- **Cualquier pantalla**: desde ventanas de 640×400 hasta 4K y ultrapanorámicas 21:9 / 32:9. Recuerda el tamaño y la posición de la ventana.

## Capturas

| Claro | Oscuro |
|---|---|
| **Explorar mods de Hollow Knight** | |
| ![Explorar mods de Hollow Knight, claro](docs/hollowknight-light.webp) | ![Explorar mods de Hollow Knight, oscuro](docs/hollowknight-dark.webp) |
| **Ficha de un mod** | |
| ![Ficha de un mod, claro](docs/details-light.webp) | ![Ficha de un mod, oscuro](docs/details-dark.webp) |
| **Mods instalados** | |
| ![Mods instalados, claro](docs/installed-light.webp) | ![Mods instalados, oscuro](docs/installed-dark.webp) |
| **Perfiles** | |
| ![Perfiles, claro](docs/profiles-light.webp) | ![Perfiles, oscuro](docs/profiles-dark.webp) |
| **Configuración de los mods** | |
| ![Configuración de los mods, claro](docs/mod-settings-light.webp) | ![Configuración de los mods, oscuro](docs/mod-settings-dark.webp) |

### Los nueve estilos

Cada estilo tiene su versión clara y su versión oscura. Se cambia en **Temas**, o con el sol o la luna que hay junto al logo para pasar de claro a oscuro.

| Claro | Oscuro |
|---|---|
| **Aguja (por defecto)** | |
| ![Aguja (por defecto), claro](docs/style-needle-light.webp) | ![Aguja (por defecto), oscuro](docs/style-needle-dark.webp) |
| **Abismo** | |
| ![Abismo, claro](docs/style-abyss-light.webp) | ![Abismo, oscuro](docs/style-abyss-dark.webp) |
| **Navegante** | |
| ![Navegante, claro](docs/style-seafarer-light.webp) | ![Navegante, oscuro](docs/style-seafarer-dark.webp) |
| **Eclipse** | |
| ![Eclipse, claro](docs/style-eclipse-light.webp) | ![Eclipse, oscuro](docs/style-eclipse-dark.webp) |
| **Pesadilla** | |
| ![Pesadilla, claro](docs/style-nightmare-light.webp) | ![Pesadilla, oscuro](docs/style-nightmare-dark.webp) |
| **Crisálida** | |
| ![Crisálida, claro](docs/style-cocoon-light.webp) | ![Crisálida, oscuro](docs/style-cocoon-dark.webp) |
| **Rosario** | |
| ![Rosario, claro](docs/style-rosary-light.webp) | ![Rosario, oscuro](docs/style-rosary-dark.webp) |
| **Alma de acero** | |
| ![Alma de acero, claro](docs/style-steel-soul-light.webp) | ![Alma de acero, oscuro](docs/style-steel-soul-dark.webp) |
| **Flor** | |
| ![Flor, claro](docs/style-flower-light.webp) | ![Flor, oscuro](docs/style-flower-dark.webp) |

## Instalación

### Windows

1. Descarga `Loomfly-windows.zip` de la [última versión](../../releases/latest) y extráelo. Dentro hay un único archivo portable, `Loomfly.exe` (también se puede descargar suelto), sin instalador.
2. Ábrelo. Loomfly busca los juegos en Steam, GOG y la aplicación de Xbox; si no encuentra alguno, elige tú su carpeta o su ejecutable.
3. Instala un mod y pulsa **Jugar**.

**Requisitos:** Windows 10 u 11 con [Microsoft Edge WebView2](https://developer.microsoft.com/microsoft-edge/webview2/) (viene con Windows; si faltara, Loomfly se abre en el navegador).

**«Windows protegió su PC»:** el ejecutable no está firmado, así que SmartScreen puede avisar la primera vez: pulsa *Más información → Ejecutar de todas formas*. Cada versión la compila GitHub Actions a partir del código de este repositorio y se publica con sus sumas SHA-256.

### macOS y Linux

Descarga `Loomfly-macos-arm64.zip` (Apple Silicon) o `Loomfly-macos-amd64.zip` (Intel), o `Loomfly-linux-amd64.tar.gz` / `Loomfly-linux-arm64.tar.gz`.

- **macOS:** descomprime y mueve **Loomfly.app** a Aplicaciones. No está notarizada por Apple, así que la primera vez haz clic derecho y elige *Abrir*. Si macOS dice que está dañada, ejecuta una vez `xattr -cr /Applications/Loomfly.app`.
- **Linux:** extrae y ejecuta `./Loomfly`, o `./install.sh` para añadirlo al menú de aplicaciones.
- Loomfly se abre en su propia ventana si tienes Chrome, Edge, Brave, Chromium o Vivaldi; si no, en tu navegador. Al cerrar la ventana se cierra.
- Encuentra los juegos en Steam (también Flatpak, Snap y todas las bibliotecas), Heroic, Lutris y `/Applications`; si no, elige la carpeta con el explorador de carpetas de Loomfly.
- **Linux con Steam:** Loomfly te enseña una línea para las opciones de lanzamiento del juego (`"…/Loomfly/steam-launch.sh" %command%`). Con ella cargan los mods, sea el juego nativo o vaya con Proton, antes se bajan tus partidas de la nube, funciona también desde la biblioteca de Steam y los perfiles pueden tener sus propias partidas. No está disponible si Steam es un Flatpak o un Snap.
- **Silksong, versión nativa de macOS:** Loomfly arranca el juego con `run_bepinex.sh` de BepInEx. Para iniciarlo con mods también desde Steam, pon en las opciones de lanzamiento `./run_bepinex.sh %command%`.
- **Silksong con Wine, o con Steam en Flatpak o Snap:** añade `WINEDLLOVERRIDES="winhttp=n,b"` a las opciones de lanzamiento o al entorno del juego (Loomfly también lo indica). Hollow Knight no necesita nada más.

### Steam Deck

1. En **Modo Escritorio**, descarga la versión de Linux, extráela y ejecuta `Loomfly`.
2. En **Ajustes → Steam Deck y mando**, pulsa **Preparar**. Instala Loomfly en tu carpeta personal, lo añade a tu biblioteca de Steam y, si hace falta, instala Chromium para su ventana.
3. Cuando Loomfly avise de las opciones de lanzamiento del juego, pulsa **Hazlo por mí**.
4. En **Modo Juego**, Loomfly está en tu biblioteca, en la pestaña de juegos que no son de Steam.

### Dónde guarda las cosas

| Qué | Silksong | Hollow Knight |
|---|---|---|
| Mods | `<juego>/BepInEx/plugins/<Autor-Mod>/` (igual que r2modman y Gale) | `<juego>/hollow_knight_Data/Managed/Mods/<Mod>/` (igual que Scarab) |
| Mods desactivados | `<juego>/BepInEx/loomfly_disabled/` | `…/Mods/Disabled/` |
| Registro de mods instalados | `<juego>/BepInEx/loomfly-state.json` | `…/Mods/loomfly-state.json` |

Los ajustes, perfiles y la caché de descargas están en `%APPDATA%\Loomfly` en Windows, `~/Library/Application Support/Loomfly` en macOS y `~/.config/Loomfly` en Linux.

### Cómo guarda un perfil sus propias partidas

Con la versión de Steam, tus partidas de siempre se quedan donde están. Loomfly abre el juego con otro sitio donde buscarlas:

- **Windows:** el juego recibe un doble de tu carpeta de usuario en `%APPDATA%\Loomfly\spaces`, hecho de enlaces a la de verdad, donde solo cambia la carpeta del juego. Para eso, mientras el juego está abierto Loomfly añade un valor en `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\User Shell Folders`: el sitio de `LocalLow`, que es el que Windows ya usa. Los enlaces y el valor se quitan al cerrar el juego.
- **Linux:** lo mismo, con un doble de `~/.config` o una copia de la carpeta de Proton del juego.

Con otras copias del juego en Windows, que no tienen nube, las partidas del perfil se colocan antes de abrir el juego y las tuyas vuelven al cerrarlo, siempre con copia de seguridad. Loomfly también guarda copias de las partidas de cada perfil.

Para dejar un juego limpio: **Ajustes → Zona peligrosa → Quitar todo el modding**. Las partidas y los perfiles no se tocan.

## Compilar, traducir y publicar versiones

Las instrucciones completas están en el [README en inglés](README.md#building-from-source). En resumen:

- **Compilar:** Go 1.26 o posterior y los comandos de la sección *Building from source*. Se compila para los tres sistemas desde Windows, Linux o macOS.
- **Publicar una versión:** `git tag v2.1.0` y `git push origin v2.1.0`. GitHub compila las descargas de Windows, macOS y Linux y crea la versión automáticamente.
- **Traducir:** los textos están en `web/locales/` y `i18n_backend.go`; `node scripts/check-i18n.js` comprueba que no falte nada.

## Firma y privacidad

Loomfly está solicitando la firma gratuita de la [SignPath Foundation](https://signpath.org). La política completa está en inglés, en [Code signing policy](README.md#code-signing-policy).

Loomfly no tiene cuentas, anuncios, estadísticas ni telemetría. Solo se conecta a Thunderstore y GitHub (y a las webs donde se alojan los mods de Hollow Knight) para el catálogo, las fichas y las descargas, y a GitHub para saber si hay una versión nueva, que se puede desactivar en *Ajustes → Loomfly*. El tiempo de juego, las partidas y los ajustes nunca salen de tu equipo.

## Licencia

Loomfly se publica con la [licencia MIT](LICENSE). Incluye componentes de terceros con sus propias licencias; consulta [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

*Hollow Knight* y *Hollow Knight: Silksong* son marcas de Team Cherry. Loomfly es una herramienta no oficial hecha por fans, sin relación con Team Cherry ni con Thunderstore.
