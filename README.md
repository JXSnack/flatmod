<p align="center"><img width="128px" src=".docs/flatmod.png"/></p>

<h1 align="center">flatmod

<a href="https://wiki.snackbag.net/w/flatmod"><img src="https://img.shields.io/badge/documentation-in_progress-red"></a>
<a href="https://github.com/flatmod/plugin"><img src="https://img.shields.io/badge/intellij_plugin-available-green?logo=github"></a>
</h1>

> [!IMPORTANT]
> Flatmod is still in development and undergoing changes, however none of them should break your
> code if you decide to use it. It is stable enough to try, but shouldn't be something you 
> depend on.

An opinionated reimagination of the Minecraft modding toolchain, to ease coordination of
multiple developers on small projects and streamline multiloader development. It's designed for
users experienced with modding working in teams.

Flatmod enforces a flat code structure. In turn, code becomes less intertwined, less dependent and
more testable. Other developers can quickly find where changes should be made and can be assured 
that they have the intended effect everywhere.

Using its own build system, Flatmod removes common chores like build scripts and dependency version
upkeep by letting you configure follow-repositories, encouraging the spread of independent features 
over multiple mods.

Usage can be found at [wiki.snackbag.net/flatmod](https://wiki.snackbag.net/flatmod).

<img src=".docs/badge.png"/>

## Planned features

- Nondestructive IntelliJ config generator
- Run with debugger
- Java comment preprocessor
- Multiversion support

## Made with Flatmod

- [flattools](https://github.com/JXSnack/flattools) - Development QOL for flat multiloader development
- [Organized Creative](https://github.com/snackbag/organized-creative) - Reorganizes the creative 
  inventory

## Honorable mentions

[@ThePinkPotato](https://github.com/ThePinkPotato/) for the icon and human intelligence banner