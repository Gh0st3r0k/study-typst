# Typst Practice

Learn Typst by making seven small documents. Each level gives you a typesetting task, an editor and a hint. Write your solution, compile it locally and compare the PDF with the assignment. The exercises and interface are in Russian. This guide includes the English meanings of the controls.

## Download and start

Choose the archive for your computer. Each download includes the launcher and Typst 0.14.2. The seven exercises work offline after extraction.

| Platform | Download | Double-click |
| --- | --- | --- |
| Windows x64 | [Windows ZIP](https://github.com/Gh0st3r0k/study-typst/raw/refs/heads/main/downloads/Typst-Windows-x64.zip) | `Start.exe` |
| Linux x64 | [Linux ZIP](https://github.com/Gh0st3r0k/study-typst/raw/refs/heads/main/downloads/Typst-Linux-x64.zip) | `Start` |

1. Extract the **entire archive** to a folder. Keep the launcher and the `tools` directory together.
2. Double-click the launcher. It starts a local server and opens your default browser. Use a browser with a built-in PDF viewer.
3. Keep the launcher running while you practice. To quit, stop the launcher process. Closing the browser tab leaves the server running.

## Try your first exercise

Choose **Уровень 1 · Первая заметка** (Level 1 · First note). The assignment asks for a heading, two paragraphs about your day and one bold word. Start with this fragment, then add a second paragraph of your own.

```typst
= Наблюдения

Сегодня я набрал своё *первое* слово в Typst.
```

Click **Собрать PDF** (Build PDF). The preview shows the compiled document. If Typst reports an error, use the line and column in the message to locate the problem, edit the source and build again. Open **Подсказка** (Hint) if you get stuck.

Compare the PDF with the prompt. After a successful build of a nonempty solution, click **Отметить выполненным** (Mark complete) when you are satisfied. Completion is self-assessed. Editing the solution clears its completion mark. Click **Следующий уровень** (Next level) or use the level selector to move freely between exercises.

## Levels

| Level | What you make | What you practice |
| --- | --- | --- |
| 1 | A short note | Headings, paragraphs and bold text |
| 2 | A packing list | Subheadings and bullet lists |
| 3 | An event invitation | A5 pages, alignment and color |
| 4 | A geometry worksheet | Display equations, powers and arithmetic |
| 5 | A timetable | Tables, columns and headers |
| 6 | Three term cards | Functions, parameters and reusable layout |
| 7 | A multi-section booklet | Outlines, section numbers, references and page numbers |

## Saving your work

Drafts, the selected level and completion marks are saved automatically in the current browser profile. Reopen the app in the same browser and profile to resume. Clearing site data removes those drafts. To keep a separate copy, copy your source to a `.typ` file or use the PDF viewer's download control after compiling.

## Troubleshooting

| Symptom | What to do |
| --- | --- |
| The browser does not open | With the launcher running, open `http://127.0.0.1:28461` manually. |
| A second launch reports that the address is in use | Reopen the existing session at the address above. If another application owns port 28461, free the port and relaunch. |
| Linux refuses to start the launcher or compiler | In the file manager's permissions settings, allow execution of both `Start` and `tools/typst`. |
| Building reports a missing executable | Extract the whole ZIP again. The launcher expects `tools/typst.exe` on Windows or `tools/typst` on Linux. |
| The editor works but the preview is blank after a successful build | Enable inline PDF viewing in the browser settings. |
| A large document fails | Each build accepts up to 256 KiB of source and has a 20-second timeout. The editor supports one source file per exercise. |

## Build and modify the app

Install a current Go toolchain and download the official Typst 0.14.2 CLI for the target platform. From the repository root, build the launcher for your current system.

**Linux**

```sh
go build -o Start main.go
```

**Windows (PowerShell)**

```powershell
go build -o Start.exe main.go
```

Create a `tools` directory beside the launcher and place the extracted Typst executable there using the filename listed above. Launch the app and compile the first exercise to verify your build. The packaged downloads include the compiler's license in `tools/LICENSE`. [Official Typst 0.14.2 release](https://github.com/typst/typst/releases/tag/v0.14.2)

The exercises, hints, editor and progress tracking live in `index.html`. To add a level, append a title, task and hint to the `tasks` array. Existing drafts use the array index as their level ID, so appending preserves their associations. Rebuild the launcher after changing the page because Go embeds it at build time.

The launcher in `main.go` listens on the loopback interface. For each build it writes the editor contents to a temporary directory, invokes Typst with that directory as the project root, returns the PDF or compiler diagnostics, and removes the temporary files.
