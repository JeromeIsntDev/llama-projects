# Project Description
This project is a simple guide on how to use CMake and how to maintain it with
dependencies. The information provided is the bare minimum to get started and
is a good jumping off point for anything more complex. CMake is not a build system, 
but instead it is a project file generator. A `CMakeLists.txt` must be in the root folder.
This is where the configuration will start.
> Model used for Consulting: Qwen 4 (No Generated Code)
> Model used for Formatting: Gemma 4 (Generated Markdown)

# Chapters
1. [How-to Use Standalone](#1-how-to-use-standalone)
2. [How-to Use with IDEs (Visual Studio)](#2-how-to-use-with-ides-visual-studio)

# 1. How-To Use Standalone

## Prerequisites

- CMake 3.23 or newer. Version 3.23 is the recommended minimum to access modern
  features such as `CMAKE_UNITY_BUILD`.
- You can download CMake at the official site [here](https://cmake.org/download/)
- A C++ compiler (GCC/MinGW, MSVC or Clang).
- A generator. CMake picks the default for your platform if none is given.

## Step 1 - Configuration

Before compiling we need to configure the CMake. Run this in the same directory
as the `CMakeLists.txt`:

```bash
cmake -S . -B build
```

- `-S` tells CMake where is the `CMakeLists.txt` file. The `.` is the argument;
  telling CMake that the file is in the same/current directory as where the
  command is being ran from.
- `-B` specifies the build folder name and CMake will create it for us.

### Optional Directives/Flags

`-G` specifies the generator to use:

```bash
cmake -S . -B build -G "{your choice of generator}"
```

Available generators can be found by running `cmake --help`. CMake picks the
default for your platform if none is given.

Variables can be passed in to the CMake configuration with `-D`, followed
directly with the variable name. Without specifying any flags no debug symbols
will appear, so include the build type when configuring:

```bash
cmake -S . -B build -DCMAKE_BUILD_TYPE=Debug
```

If built for release, replace accordingly.

When configuring for Visual Studio, there is no need to specify the build type.
It can be specified at build time with `--config Debug`.

```bash
cmake --build build-vs --config Debug
```

## Step 2 - Compiling

To compile, run:

```bash
cmake --build build --parallel 8
```

- `--build` specifies where you generated the files from the configuration
  step, looks into it and runs the commands for the generated files.
- `--parallel 8` specifies how many concurrent builds to perform. By default,
  Makefiles use 1. By specifying this, you allow CMake to use your CPU cores
  effectively and reduce overall build time.

The executable can be found in one of the directories or sub-directories of the
build folder.

## Step 3 - Keeping Build Output Out Of Git

Add the `build` directory, or whatever you named it, to the `.gitignore`.
Builds should not be committed to the repo. The `CMakeLists.txt` should be the
only source on how the project is built.

Once the configuration is done, there is no need to reconfigure again if any
src files are changed. Running the build step will update the build files
accordingly.

## Step 4 - Writing The CMakeLists.txt

### Declaring The Project

```cmake
cmake_minimum_required(VERSION 3.23)
project(SomeProjectName)
```

### Adding An Executable

Create an executable with the name and then a list of src files to compile. The
src file paths are relative to the `CMakeLists.txt`. Another way to refer to an
executable is a target; targets are how src files are defined, include
directories, libraries to search, compiler flags and etc.

```cmake
add_executable(app src/main.cpp)
```

Src files can also be listed across several lines:

```cmake
add_executable(app
  main.cpp
  thing.cpp)
```

More control can be used with the `target_sources` command:

```cmake
add_executable(app)
target_sources(app PRIVATE main.cpp)

if(WIN32)
  target_sources(app PRIVATE win32_thing.cpp) # appending files to the target
endif()
```

`PRIVATE` states that the file strictly belongs to the target.

### Selecting The C++ Standard

When using new features from C++20 and higher, there may be a need to add
compile flags to enable those features. Instead of hardcoding those features we
can tell CMake to compile them as a feature:

```cmake
target_compile_features(app PRIVATE cxx_std_23)
```
> Note: As of editing this file, C++26 support does not exist for every compiler.


### Linking Extra Libraries (MinGW/MSYS Only)

Only for GCC users using MinGW and MSYS. This can be commented out if not
needed:

```cmake
if(MINGW)
  target_link_libraries(app PRIVATE stdc++exp)
endif()
```

### Sharing Code With Libraries

Often we will have targets that need to share common code. We can create a
static or dynamic library:

```cmake
add_library(thing lib/thing.cpp)
target_include_directories(thing INTERFACE lib/)
```

After which we can use `target_link_libraries` on other executables to link to
the files. Using `target_include_directories` tells CMake to include headers
from that directory into all targets specified:

- `INTERFACE` will include the headers to only what it is linked to.
- `PRIVATE` will include the headers to itself only.
- `PUBLIC` will include the headers to itself and what is linked to.

### Fetching Dependencies

Using external dependencies can be tricky based on how you choose to do it. The
common practice, but not the best, is to directly clone the dependency from Git
and build alongside the project.

By adding `include(FetchContent)` to the `CMakeLists.txt` we add the module to
the project, allowing us to fetch third party dependencies. A dependency can be
declared as follows:

```cmake
include(FetchContent)

FetchContent_Declare(
  SDL3 # Name of Dependency
  GIT_REPOSITORY *some git repo link*
  GIT_TAG *tag or branch we are cloning from*
)

FetchContent_MakeAvailable(SDL3) # Adds it to the project
```

It can now be linked to the executable:

```cmake
target_link_libraries(app PRIVATE SDL3::SDL3)
```

The additional `::` is to ensure that the SDL3 linked is from the SDL3
namespace.

### Finding Installed Dependencies

Another approach to adding dependencies, and the more common practice, is to
have the pre-compiled and installed libraries and have CMake find the package.
This method assumes that you have a package manager to help you install, like
vcpkg.

To have CMake find the package, use the `find_package` command:

```cmake
find_package(SDL3 REQUIRED)
```

To install the package, git clone the repo and the specific branch we want,
along with the `--depth 1` flag that tells git to only pull what is needed.
'find_package' looks through multiple paths in order to find the required 
package. It is recommended to state the path where your packages have been
installed with '-DCMAKE_PREFIX_PATH="your/path/"'.



# 2. How-to Use with IDEs (Visual Studio)

This method is used to integrate CMake directly with your choice of IDE,
this example uses Visual Studio.
Some advantages of doing this is to reduce linking problems and easier 
build and runs without typing cmake commands or creating a script file.

## Opening CMake with Visual Studio
Go to the root directory where the CMakeLists.txt is and open Visual Studio 
from that location. This can be done by right-clicking blank space inside 
the File Explorer, and selecting the 'Open with Visual Studio' option. 
If this option does not show up for you, you either have the context setting
turned off or you do not have a version Visual Studio installed. Either way,
you can also open it via opening it from Visual Studio. 
![alt text](visual_studio/context_menu.png)\
Once you do, you will realize that the CMake will be automatically
configured and the top bar will look something like this:
![alt text](visual_studio/top_bar.png)\
You now can run the build directly by pressing the filled 'Play' icon with 
the name of your Application. All executables will show up in the dropdown.
If you check your project folder, you will find 2 new folders '.vs' and 'out'.
You may delete the 'out' folder if you ever want a clean configuration.
To rebuild, simply go to the CMakeLists.txt in Visual Studio and press 'Ctrl+S'.
The '.vs' folder is data used by Visual Studio on your device and should be .gitignore.


# Disclaimer & Usage
- AI will only be used as a consult and may be used to provide examples.
- No code in this particular project is written or generated by AI; This 
includes comments and notes
- AI has been used to format comments, notes and README.md.

# Resources
- [CMake Crash Course for People Who Hate CMake](https://youtu.be/nCorGsj0lDw?si=0183OjNytJ5CiG7y)
- [CMake FULL practical Guide!](https://youtu.be/IBgfeZME2Vw?si=gWNSMVCzgWzIprsV)
