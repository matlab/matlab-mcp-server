<!--
Source English Markdown:
- File: ./README.md
- Branch: main
- Commit: 908748b227ed7c5f153cbf67b2eb06d6a86943ef
-->

# MATLAB MCP Server

<p align="center">
  <a href="../README.md">English</a> •
  Español •
  <a href="README.ja.md">日本語</a> •
  <a href="README.ko.md">한국어</a> •
  <a href="README.zh-cn.md">简体中文</a>
</p>

Ejecute MATLAB® con aplicaciones de IA mediante el servidor oficial MATLAB MCP Server de MathWorks®. MATLAB MCP Server permite a las aplicaciones de IA:

- Iniciar y cerrar MATLAB.
- Escribir y ejecutar código de MATLAB.
- Evaluar el estilo y la corrección del código de MATLAB.

Si utiliza Claude Code®, GitHub® Copilot CLI u OpenAI® Codex, MathWorks recomienda instalar este servidor MCP mediante [Agentic Toolkit Installer (GitHub)](https://github.com/matlab/agentic-toolkit-installer), que es la forma más sencilla de configurar estos agentes de programación con IA para que utilicen MATLAB y Simulink. 

De lo contrario, puede instalar este servidor MCP manualmente siguiendo las instrucciones de [Configuración manual](#configuración-manual).

## Tabla de contenido

- [Configuración manual](#configuración-manual)
  - [Claude Code](#claude-code)
  - [Claude Desktop](#claude-desktop)
  - [GitHub Copilot en Visual Studio Code](#github-copilot-en-visual-studio-code)
  - [Codex](#codex)
- [Argumentos](#argumentos)
- [Herramientas](#herramientas)
- [Recursos](#recursos)
- [Telemetría](#telemetría)
- [Consideraciones de seguridad](#consideraciones-de-seguridad)
- [Licencia y uso](#licencia-y-uso)
- [Contactar con soporte](#contactar-con-soporte)

## Configuración manual

Para configurar MATLAB MCP Server manualmente, en lugar de utilizar [Agentic Toolkit Installer (GitHub)](https://github.com/matlab/agentic-toolkit-installer), siga estas instrucciones:

1. Instale [MATLAB (MathWorks)](https://www.mathworks.com/help/install/ug/install-products-with-internet-connection.html) R2021a o posterior y agréguelo al PATH del sistema.
1. El servidor es compatible con cualquier aplicación de IA que utilice Model Context Protocol. Para configurar MATLAB MCP Server para Claude Desktop, vaya directamente a las instrucciones de [Claude Desktop](#claude-desktop). Para configurar el servidor para otras aplicaciones, siga estas instrucciones:

   - Para Windows o Linux, [**descargue la última versión**](https://github.com/matlab/matlab-mcp-server/releases/latest). (Alternativamente, puede **compilar desde el código fuente**: instale [Go](https://go.dev/doc/install) y compile el binario con `go install github.com/matlab/matlab-mcp-server/cmd/matlab-mcp-server@latest`).
    
   - Para macOS, primero descargue la última versión ejecutando el siguiente comando en su terminal:
     - Para procesadores Apple silicon, ejecute:
          ```sh
          curl -L -o ~/Downloads/matlab-mcp-server https://github.com/matlab/matlab-mcp-server/releases/latest/download/matlab-mcp-server-macos-arm64
          ```
      - Para procesadores Intel, ejecute:
          ```sh
          curl -L -o ~/Downloads/matlab-mcp-server https://github.com/matlab/matlab-mcp-server/releases/latest/download/matlab-mcp-server-macos-x64
          ```
      A continuación, otorgue permisos de ejecución al binario descargado para poder ejecutar MATLAB MCP Server:

      ```sh
      chmod +x ~/Downloads/matlab-mcp-server
      ```

1. Agregue MATLAB MCP Server a su aplicación de IA. Puede encontrar instrucciones para agregar servidores MCP en la documentación de su aplicación de IA. Puede encontrar las instrucciones para Claude Code®, Claude Desktop® y GitHub Copilot en Visual Studio® Code en la siguiente sección. Tenga en cuenta que puede personalizar el servidor especificando [argumentos](#argumentos) opcionales.

### Claude Code

En su terminal, ejecute el siguiente comando, recordando insertar la ruta completa al binario del servidor que obtuvo en la configuración:

```sh
claude mcp add --transport stdio matlab -- /rutacompleta/al/binario-de-matlab-mcp-server
```

Puede personalizar el servidor especificando [argumentos](#argumentos) opcionales. Observe el separador `--` entre las opciones de Claude Code y los argumentos del servidor:

```sh
claude mcp add --transport stdio matlab -- /rutacompleta/al/binario-de-matlab-mcp-server --initial-working-folder=/home/username/myproject
```

Para obtener más información sobre cómo agregar servidores MCP en Claude Code, consulte [Add a local stdio server (Claude Code)](https://docs.claude.com/en/docs/claude-code/mcp#option-3%3A-add-a-local-stdio-server). Para eliminar el servidor posteriormente, ejecute:

```sh
claude mcp remove matlab
```

### Claude Desktop

Instale MATLAB MCP Server en Claude Desktop mediante el paquete MATLAB MCP Server.

1. Instale la extensión Filesystem en Claude Desktop para permitir que Claude lea y escriba archivos en su sistema. En Claude Desktop, haga clic en **Settings > Extensions > Browse extensions**. Busque la extensión Filesystem desarrollada por Anthropic y haga clic en **Install**. Especifique las carpetas a las que desea permitir el acceso del servidor MCP, luego cambie el botón **Disabled** a **Enable** para habilitar la extensión Filesystem.
   
2. Descargue el paquete MATLAB MCP Server `matlab-mcp-server.mcpb` desde la página de la [última versión](https://github.com/matlab/matlab-mcp-server/releases/latest). 

3. Para instalar el paquete MATLAB MCP Server como extensión de escritorio, haga doble clic en el archivo `matlab-mcp-server.mcpb` descargado y haga clic en **Install** en Claude Desktop. (Alternativamente, navegue en Claude a **File menu > Settings > Extensions > Advanced Settings > Install Extension** y seleccione el archivo `matlab-mcp-server.mcpb`. Haga clic en **Install**).

Para personalizar el comportamiento de MATLAB MCP Server, navegue a **Settings > Extensions > Configure**, donde puede modificar los [argumentos](#argumentos) del servidor.
   
### GitHub Copilot en Visual Studio Code

En su área de trabajo de VS Code, cree un archivo llamado `.vscode/mcp.json`. Inserte el siguiente código JSON, recordando especificar la ruta completa al binario del servidor que obtuvo en la configuración, así como cualquier [argumento](#argumentos). Luego, guarde el archivo. (Tenga en cuenta que, en Windows, las rutas requieren barras invertidas adicionales como caracteres de escape).

```json
{
    "servers": {
        "matlab": {
            "type": "stdio",
            "command": "C:\\rutacompleta\\a\\matlab-mcp-server-windows-x64.exe",
            "args": []
        }
    }
}
```
Para obtener más información sobre el uso de servidores MCP en VS Code, consulte [Add and Manage MCP servers in VS Code (VS Code)](https://code.visualstudio.com/docs/copilot/customization/mcp-servers#_configure-the-mcpjson-file).

### Codex

En su terminal, ejecute el siguiente comando, recordando insertar la ruta completa al binario del servidor que obtuvo en la configuración:

```sh
codex mcp add matlab -- /fullpath/to/matlab-mcp-server-binary
```

Puede personalizar el servidor especificando [argumentos](#argumentos) opcionales. Por ejemplo:

```sh
codex mcp add matlab -- /fullpath/to/matlab-mcp-server-binary --initial-working-folder=/home/username/myproject
```

> [!NOTE]
> **Usuarios de Windows:** Codex no reenvía la variable de entorno `WINDIR`, que se necesita para ejecutar MATLAB y Simulink (consulte #32).
>
> Para agregar la variable, abra su archivo de configuración de Codex en `C:\Users\<username>\.codex\config.toml` y agregue `env_vars = ["WINDIR"]` a la sección `[mcp_servers.matlab]`:
>
> ```toml
> [mcp_servers.matlab]
> command = 'C:\fullpath\to\matlab-mcp-server-windows-x64.exe'
> args = []
> env_vars = ["WINDIR"]
> ```

> [!NOTE]
> **Usuarios de Linux:** Codex no reenvía la variable de entorno `DISPLAY`, que se necesita para mostrar el escritorio de MATLAB y las ventanas de figuras cuando el servidor MCP inicia MATLAB. Sin ella, no aparece ninguna ventana de MATLAB, aunque su código se ejecute.
>
> Para agregar la variable, abra su archivo de configuración de Codex en `~/.codex/config.toml` y agregue `env_vars = ["DISPLAY"]` a la sección `[mcp_servers.matlab]`:
>
> ```toml
> [mcp_servers.matlab]
> command = "/fullpath/to/matlab-mcp-server-linux-x64"
> args = []
> env_vars = ["DISPLAY"]
> ```

## Argumentos

Para personalizar el comportamiento del servidor, especifique los argumentos de una de las siguientes formas:
- Inserte los argumentos en los ajustes de configuración de su aplicación de IA (generalmente un archivo `.json`).
- Introduzca los argumentos como indicadores de interfaz de línea de comandos (CLI) al iniciar el servidor. 
- Use variables de entorno, especificadas en su CLI o en los ajustes de configuración de la aplicación. Para derivar el nombre de la variable de entorno a partir de un indicador de CLI, agregue el prefijo `MW_MCP_SERVER_`, convierta a mayúsculas y reemplace los guiones (`-`) por guiones bajos (`_`). Por ejemplo, el argumento `--matlab-root` se convierte en la variable de entorno `MW_MCP_SERVER_MATLAB_ROOT`. Los indicadores de CLI tienen prioridad sobre las variables de entorno si se utilizan ambos.

| Argumento | Descripción | Ejemplo |
| ------------- | ------------- | ------------- |
| help | Muestra información de ayuda para todos los argumentos. | `--help` |
| version | Muestra la versión de MATLAB MCP Server. | `--version` |
| matlab-root | Ruta completa que especifica qué versión de MATLAB iniciar. No incluya `/bin` en la ruta. De forma predeterminada, el servidor intenta encontrar la primera versión de MATLAB en el PATH del sistema. | Windows: `--matlab-root=C:\\Program Files\\MATLAB\\R2026a` <br><br> Linux/macOS: `--matlab-root=/home/usr/MATLAB/R2026a`<br><br>Como variable de entorno: `MW_MCP_SERVER_MATLAB_ROOT=/home/usr/MATLAB/R2026a` |
| initialize-matlab-on-startup | Para inicializar MATLAB tan pronto como inicie el servidor, establezca este argumento en `true`. De forma predeterminada, MATLAB solo se inicia cuando se llama a la primera herramienta. | `--initialize-matlab-on-startup=true` |
| initial-working-folder | Especifique la carpeta donde MATLAB se inicia. Si no especifica un valor, MATLAB se inicia en la ruta del primer [Root (MCP)](https://modelcontextprotocol.io/specification/latest/client/roots) de su aplicación de IA. Si no ha definido un root, MATLAB se inicia en estas ubicaciones: <br> <ul><li>Linux: `/home/username` </li><li> Windows: `C:\Users\username\Documents`</li><li>Mac: `/Users/username/Documents`</li></ul> | Windows: `--initial-working-folder=C:\\Users\\username\\MyProject` <br><br> Linux/macOS: `--initial-working-folder=/Users/username/MyProject` |
| matlab-display-mode | Especifique si se muestra el escritorio de MATLAB. Use el modo `desktop` (predeterminado) para mostrar el escritorio de MATLAB. Use el modo `nodesktop` para utilizar MATLAB solo desde su aplicación de IA, sin el escritorio de MATLAB. Tenga en cuenta que en modo `nodesktop`, los comandos que requieren una interfaz gráfica (como `edit`, `open`, `open_system`, `uifigure` y `appdesigner`) seguirán abriendo ventanas de MATLAB en su escritorio. | `--matlab-display-mode=nodesktop` |
| matlab-session-mode | Especifique si el servidor MCP inicia una nueva sesión de MATLAB o se conecta a una sesión de MATLAB existente (compatible con MATLAB R2023a en adelante). El valor predeterminado es el modo **`auto`**.<br><br> **Modo `new`:** El servidor MCP inicia una nueva sesión de MATLAB. <br><br>**Modo `auto` (predeterminado):** El servidor intenta conectarse a una sesión de MATLAB existente, que debe haber configurado para el modo `existing` siguiendo las instrucciones siguientes. Si el servidor no puede encontrar una sesión de MATLAB existente, inicia una nueva. <br><br>**Modo `existing`:** El servidor intenta conectarse a una sesión de MATLAB existente. En este modo, el servidor ignora los argumentos `matlab-root` y `initial-working-folder`, y escribe una advertencia en su registro. Debe haber configurado su sesión de MATLAB previamente para usar este modo, siguiendo estos pasos:<br><br><ol><li>Si está usando el modo `existing` por primera vez, ejecute `./matlab-mcp-server --setup-matlab`.<br><br>Este comando instala un complemento llamado MATLAB MCP Server Toolbox en MATLAB. Puede personalizar el comando con otros argumentos de esta tabla. Por ejemplo, para especificar qué versión de MATLAB usar para instalar la toolbox, puede usar `./matlab-mcp-server --setup-matlab --matlab-root=/home/usr/MATLAB/R2026a`.<br><br>Para Claude Desktop, debe descargar el binario de MATLAB MCP Server siguiendo las instrucciones en [Configuración manual](#configuración-manual) antes de ejecutar `./matlab-mcp-server --setup-matlab`.<br><br></li><li>En la ventana de comandos de una sesión de MATLAB en ejecución, ejecute `shareMATLABSession()`. El servidor MCP se conectará a esta sesión de MATLAB cuando inicie el servidor con `--matlab-session-mode=existing` o `--matlab-session-mode=auto`. Si está ejecutando múltiples sesiones de MATLAB, el servidor se conecta a la sesión de MATLAB donde ejecutó más recientemente el comando `shareMATLABSession()`.<br><br>Como alternativa a ejecutar `shareMATLABSession()` manualmente, puede agregar el comando a su [Startup Script (MathWorks)](https://www.mathworks.com/help/matlab/ref/startup.html) de MATLAB.</li></ol> | `--matlab-session-mode=existing` |
| extension-file | Para usar herramientas MCP personalizadas, proporcione una ruta a un archivo JSON que defina sus herramientas. También puede usar múltiples archivos de extensión. Para obtener más información sobre el uso de herramientas personalizadas, consulte [Use Custom Tools with the MATLAB MCP Server](guides/custom-tools.es.md). | <br><br>Windows: `--extension-file=C:\\Users\\name\\my-tools.json` <br><br> Linux/macOS: `--extension-file=/path/to/my-tools.json` <br><br> **Uso de múltiples archivos de extensión:**<br><br>Windows:`--extension-file=C:\\path\\to\\tools-1.json --extension-file=C:\\path\\to\\tools-2.json`<br><br>Linux/macOS:`--extension-file=/path/to/tools1.json --extension-file=/path/to/tools2.json` <br><br> **Uso de variables de entorno:** <br><br> Windows: `MW_MCP_SERVER_EXTENSION_FILE=C:\Users\name\tools1.json;C:\Users\name\tools2.json` <br><br> Linux/macOS: `MW_MCP_SERVER_EXTENSION_FILE=/path/to/tools1.json:/path/to/tools2.json` |
| log-folder | Especifique la carpeta donde el servidor MCP almacena los archivos de registro. Si no se especifica, el servidor usa la carpeta temporal predeterminada de su sistema operativo. | Windows: `--log-folder=C:\\Users\\name\\AppData\\Local\\Temp` <br><br> Linux/macOS: `--log-folder=/tmp/my-logs`  |
| log-level | Los niveles de registro del servidor MCP. Los valores válidos, en orden decreciente de detalle, son `debug`, `info`, `warn` y `error`. El valor predeterminado es `info`. | `--log-level=debug` |
| disable-telemetry | Para deshabilitar el envío de información sobre la experiencia del usuario, establezca este argumento en `true`. Para obtener más información, consulte [Telemetría](#telemetría). | `--disable-telemetry=true` |

## Herramientas

1. `detect_matlab_toolboxes`
    - Devuelve información sobre MATLAB y las toolboxes instaladas, incluyendo números de versión.  

1. `check_matlab_code`
    - Realiza un análisis de código estático en un script de MATLAB. Devuelve advertencias sobre estilo de programación, errores potenciales, funciones obsoletas, problemas de rendimiento y violaciones de buenas prácticas. Esta es una operación de solo lectura no destructiva que ayuda a identificar problemas de calidad del código sin ejecutar el script.
    - Entradas:
        - `script_path` (string): Ruta absoluta al archivo de script de MATLAB que se desea analizar. Debe ser un archivo `.m` válido. El archivo no se modifica durante el análisis. Ejemplo: `C:\Users\username\matlab\myFunction.m` o `/home/user/scripts/analysis.m`.

1. `evaluate_matlab_code`
    - Evalúa código de MATLAB contenido en una cadena y devuelve la salida.
    - Entradas:
        - `code` (string): Código de MATLAB que se desea evaluar.
        - `project_path` (string): Ruta absoluta al directorio de su proyecto. MATLAB establece este directorio como la carpeta de trabajo actual. Ejemplo: `C:\Users\username\matlab-project` o `/home/user/research`.

1. `run_matlab_file`
    - Ejecuta un script de MATLAB y devuelve la salida. El script debe ser un archivo de código fuente de MATLAB (`.m`) o un archivo P-code (`.p`) válido. Si un archivo de código fuente de MATLAB (`.m`) y un archivo P-code (`.p`) tienen el mismo nombre y se encuentran en la misma carpeta, MATLAB ejecuta el archivo `.p`.
    - Entradas:
        - `script_path` (string): Ruta absoluta al archivo de script de MATLAB que se desea ejecutar. Debe ser un archivo de código fuente de MATLAB (`.m`) o un archivo P-code (`.p`) válido. Ejemplo: `C:\Users\username\projects\analysis.m` o `/home/user/matlab/simulation.m`.

1. `run_matlab_test_file`
    - Ejecuta un script de pruebas de MATLAB y devuelve resultados completos de las pruebas. Diseñado específicamente para archivos de pruebas unitarias de MATLAB que siguen las convenciones del marco de pruebas de MATLAB.
    - Entradas:
        - `script_path` (string): Ruta absoluta al archivo de script de pruebas de MATLAB. Debe ser un archivo de código fuente de MATLAB (`.m`) o un archivo P-code (`.p`) válido que contenga pruebas unitarias de MATLAB. Ejemplo: `C:\Users\username\tests\testMyFunction.m` o `/home/user/matlab/tests/test_analysis.m`.

## Recursos

El servidor MCP proporciona [Resources (MCP)](https://modelcontextprotocol.io/specification/latest/server/resources) para ayudar a su aplicación de IA a escribir código de MATLAB. Para ver instrucciones sobre el uso de este recurso, consulte la documentación de su aplicación de IA que explica cómo usar recursos.

1. `matlab_coding_guidelines`
    - Proporciona estándares de programación de MATLAB completos para mejorar la legibilidad, mantenibilidad y colaboración del código. Las directrices abarcan convenciones de nomenclatura, formato, comentarios, optimización del rendimiento y manejo de errores.
    - URI: `guidelines://coding`
    - MIME Type: `text/markdown`
    - Fuente: [MATLAB Coding Standards (GitHub)](https://github.com/matlab/rules/blob/main/matlab-coding-standards.md)

1. `plain_text_live_code_guidelines`
    - Proporciona reglas y directrices para generar live scripts usando el formato de archivo Live Code de texto plano `.m`, adecuado para control de versiones y desarrollo asistido por IA. Tenga en cuenta que para ejecutar live scripts de texto plano necesita MATLAB R2025a o posterior. Para obtener más información, consulte [Live Code File Format (MathWorks)](https://www.mathworks.com/help/matlab/matlab_prog/plain-text-file-format-for-live-scripts.html).
    - URI: `guidelines://plain-text-live-code`
    - MIME Type: `text/markdown`
    - Fuente: [Plain Text Live Code Generation (GitHub)](https://github.com/matlab/rules/blob/main/live-script-generation.md)

## Telemetría

Puede ayudar a mejorar MATLAB MCP Server enviando información sobre la experiencia del usuario a MathWorks. De forma predeterminada, MCP Server envía información sobre la experiencia del usuario a MathWorks. Para deshabilitar el envío de esta información, establezca el argumento `--disable-telemetry` en `true`.

Para obtener más información, consulte la [política de privacidad de MathWorks](https://www.mathworks.com/company/trust-center/privacy-policy.html).

## Consideraciones de seguridad

Al usar MATLAB MCP Server, debe revisar y validar exhaustivamente todas las llamadas a herramientas antes de ejecutarlas. Mantenga siempre a un humano en el proceso para acciones importantes y proceda solo cuando tenga certeza de que la llamada hará exactamente lo que espera. Para obtener más información, consulte [User Interaction Model (MCP)](https://modelcontextprotocol.io/specification/latest/server/tools#user-interaction-model) y [Security Considerations (MCP)](https://modelcontextprotocol.io/specification/latest/server/tools#security-considerations).

## Licencia y uso

La licencia está disponible en el archivo [LICENSE.md](../LICENSE.md) de este repositorio de GitHub.

Los servidores MCP solo están permitidos para su uso con MATLAB de acuerdo con el Contrato de Licencia de Software de MathWorks, y no deben ser compartidos por múltiples usuarios. Contacte a MathWorks si necesita soporte para uso compartido o centralizado del servidor.

## Contactar con soporte

MathWorks le anima a utilizar este repositorio y proporcionar comentarios. Para solicitar soporte técnico o enviar una solicitud de mejora, [cree un issue en GitHub](https://github.com/matlab/matlab-mcp-server/issues) o contacte con el [soporte técnico de MathWorks](https://www.mathworks.com/support/contact_us.html).

---

Copyright 2025-2026 The MathWorks, Inc.

---
