# 3D glasses

Pumvox draws in real stereo for the red and cyan glasses that come with old 3D comics: the red lens over the left eye,
the cyan lens over the right. The logo wears the same pair.

## How a frame is made

1. The camera is copied into two eyes, one moved to the left of the centre and one to the right.
2. Each eye renders the scene on its own.
3. The two pictures are folded into one: the left eye in the red channel, the right eye in green and blue.

Through the glasses each eye sees only its own picture, and the brain puts the depth back. Near cubes come out of the
screen; the crowd sits behind it.

| Where | Renderer | Eye distance |
|---|---|---|
| The voxel world on the home | the site's own pass: two eye targets, folded in one shader on the world's pixel grid | a slider, **1.5% to 6%** of the distance to what the camera looks at, in steps of 0.5 |
| The reel on a film page | three.js `AnaglyphEffect` | its default |

## Without glasses

With the glasses off, the world keeps a thin red and cyan split on every edge, the way the lines in the logo split. It is
the look of the whole site, and it shows where the 3D sits before you put a pair on.

## The pixel grid

The world is rendered small and scaled up in whole pixels, on one grid that the loading sea and the shockwave share
too: about one world pixel for every 3 to 6 screen pixels on a desktop and 2.6 to 4 on a phone. Every effect on top of
it moves in whole pixels, so nothing ever looks soft.
