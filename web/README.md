# pmon — the site

Next.js 15 (App Router) with a static export, so it deploys as plain files.

```sh
npm install
npm run dev     # http://localhost:3000
npm run build   # static site in out/
```

## How it is put together

`lib/pmon.ts` is the program itself: state, keypresses, and the renderer that
produces the screen. It has no React in it, which is why the hero and the
tutorial can both drive it — one under your keyboard, the other under the
scroll — without two copies of the behaviour drifting apart.

`components/Tutorial.tsx` sets the entire state on each step rather than
nudging it, so scrolling backwards lands exactly where you were.

`components/Field.tsx` is decorative: instanced bars behind the hero, one per
process on an imaginary machine, via @react-three/fiber.
