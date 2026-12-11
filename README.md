# Line-of-sight planner

A ham radio path planner for Windows. Enter two stations and their antenna heights, and it shows whether they can see each other over the terrain.

## Features

- **Station input:** each station can be a place name, a Maidenhead grid locator, latitude/longitude, a click on the map, or GPS.
- **Path verdict:** clear, Fresnel zone obstructed, or blocked, using real terrain elevation and earth curvature (adjustable k-factor).
- **Terrain profile:** shows the beam line, both antennas and the first Fresnel zone for your frequency.
- **Path figures:** distance, bearings, elevations, clearance, free-space path loss and estimated knife-edge diffraction loss.
- **Coverage shading:** shows on the map what each station can see. Green is station A, yellow is station B and blue is both, with an opacity slider.

## Running it

Download [`LineofSight.exe`](LineofSight.exe) (click it, then the download button), or get it from [Releases](../../releases), and double-click it. It opens in its own Edge (or Chrome) window and exits when you close the window. It needs an internet connection for the map tiles and elevation data.

You can also open `LineofSight.html` directly in a browser.

## Building from source

1. Install [Go](https://go.dev/dl/).
2. Run:

```powershell
powershell -ExecutionPolicy Bypass -File source\build.ps1
```

This embeds `LineofSight.html` into `LineofSight.exe`.

## Data sources

- **Map tiles:** © OpenStreetMap contributors, OpenTopoMap (CC-BY-SA).
- **Elevation:** Terrain Tiles on AWS Open Data (SRTM, USGS 3DEP and others).
- **Place search:** Open-Meteo geocoding.

Buildings and trees are not in the elevation model.
