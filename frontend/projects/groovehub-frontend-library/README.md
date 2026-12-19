# GrooveHub Frontend Library

Local catalog and playground for the public `@groovehub/frontend-libs` package. The app has no backend dependency: component metadata, fixtures, search and previews are local.

Run it from `frontend/`:

```sh
npm run dev:frontend-library
```

Open `http://localhost:4175`. Search or choose a library item, switch between the 390×844 mobile, 768×1024 tablet, 1280×800 desktop and 1920×1080 large desktop frames, then copy the example code. Device previews run inside viewport-sized frames so responsive shared components receive the selected breakpoint.

Storybook remains the full component documentation and controls surface:

```sh
npm run storybook
```
