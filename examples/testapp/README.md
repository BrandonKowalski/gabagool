# gabagool v3 test app

An interactive app that opens every screen gabagool v3 ships except the graph list, with the variants worth checking on a device. After each scenario a result screen shows what came back (status, selection, typed text), and the same line goes to the log.

## Sections

- Lists: scrolling, marquee, multi-select, reorder, action buttons, images, empty, status bar, help overlay
- Keyboards: general, prefilled, URL with 5, 10 and custom shortcuts, numeric
- Confirmation: short, wrapped, image with and without text, custom buttons, status bar
- Selection: descriptions, two options, one option, back disabled, names too long to fit
- Process: plain, progress bar, cancellable, failing, instant, no progress value, image, image with text and bar
- Options List: every option type (list picker on X, keyboard, masked, URL, color picker, clickable, options shown by another option), a long list that starts at row 25, list picker on A, action buttons
- Detail: every section type on one screen (slideshow of 3 generated images, info, two dropdowns, images left and centered, a 6 row table in each grid style, a long description), images that load in the background (a progress bar after half a second, then the image after about 3 seconds, and one that fails halfway and disappears), a screen with no sections, and Y as the action button. The result shows the action and each dropdown selection
- Downloads: 3 Fetch rows, 8 rows with 2 at a time, a Fetch that fails, a Fetch that ignores cancel for 3 seconds, an HTTP download from a local test server with a throttled 5 MiB body, and auto-continue
- Toasts: bottom, top, center, three queued, a 6 second toast while a List is open, and clear
- Input: the L1 + R1 + Select chord with a 5 second hold, strict and not strict, and with no hold; input capture for A, B and Up, which shows the mapping counts and does not save the mapping
- Diagnostics: SDL compiled and linked versions, window size, renderer and vsync, log path

## On a device (NextUI)

```sh
./build.sh
```

This builds `dist/Gabagool Test.pak` for arm64 in Docker. Copy that folder to `Tools/tg5040/` on the SD card and launch it from Tools. Logs are written to `logs/` inside the pak, with debug logging on so the SDL and renderer details are recorded.

## On a desktop

```sh
ENVIRONMENT=DEV WINDOW_WIDTH=640 WINDOW_HEIGHT=480 go run ./examples/testapp
```

Arrow keys move. The A, B, X and Y keys are the face buttons, Return is Start, Space is Select, L and R are L1 and R1, and H is Menu. `-run "Section/Scenario"` opens one scenario directly (`-run x` lists them all), and `-log PATH` changes where the log goes.
