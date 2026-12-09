# CMake is not a Build System, but instead it is a project file generator.
# CMakeLists.txt must be in the root folder. This is where the configuration
# will start.


# CONFIGURATION

# Before compiling we need to configure the CMake.
# Run with 'cmake -S . -B build' in the same directory as the CMake.
# '-S' tells CMake where is the CMakeLists.txt file. The '.' is the argument;
# Telling CMake that the file is in the same/current directory as where the command is
# being ran from.
# '-B' specifies the build folder name and CMake will create it for us.
# Optional Directives/Flags:
# '-G' specifies the generator to use. 
# 'cmake -S . -B build -G "MSYS MakeFiles"'; Available generators can be found by
# running 'cmake --help'; cmake picks the default for your platform if none is given

# Without specifying any flags no debugs symbols will appear.
# When configuring you need to include '-DCMAKE_BUILD_TYPE=Debug'.
# If built for release, replace accordingly.
# Variables can be passed in to the CMake configuration with '-D',
# followed directly with the variable name.

# When configuring for Visual Studio, there is no need specify the build
# type. It can be specified at build time with '--config Debug'


# COMPILING 

# To compile, run with 'cmake --build build --parallel 8'.
# '--build' directive specifies where you generated the files from the configuration
# step, looks into it and run commands for the generated files. 
# '--parallel 8' specifies how many concurrent builds to perform. By default, MakeFiles
# use 1. By specifying, you allow CMake to use your CPU cores effectively and reduce
# overall build time.

# Add the 'build' directory or whatever you named it to the .gitignore. Builds should
# not be committed to the repo. The CMakeLists.txt should be the only source on how the 
# project is built. 
# Once the configuration is done, there is no need to reconfigure again if any src files
# are changed. Running the build step will update the build files accordingly. 
# The executable can be found in one of the directories or sub-directories.  


# CMake needs to know what version to use
# Version 3.23 is the recommended minimum to access modern features
# such as CMAKE_UNITY_BUILD
cmake_minimum_required(VERSION 3.23)

# Sets the name of the project
project(SomeProjectName)

# Create an executable with the name and then a list of src files
# to compile; The src file path are relative to the CMakeLists.txt
# Another way to refer to an executable is a target; Targets are 
# how src files are defined, include directories, libraries to search,
# compiler flags and etc. 
# Src files can be listed as:
# add_executable(app main.cpp thing.cpp)
# or
# add_executable(app
#   main.cpp
#   thing.cpp)
add_executable(app src/main.cpp)

# More control can be used with the target_sources command like so:
# add_executable(app)
# target_sources(app PRIVATE main.cpp)
#
# if(WIN32)
#   target_sources(app PRIVATE win32_thing.cpp) //appending files to the target
# endif()
# PRIVATE states that the file strictly belongs to the target

# When using new features from C++20 and higher, there may be a need
# to add compile flags to enable those features. Instead, of hardcoding
# those features we can tell CMake to compile them as a feature.
# 'target_compile_feature(app PRIVATE cxx_std_23)'
# This can be used to specify the specific version of C++ to compile in.

# Only for GCC Users using MinGW and MSYS (Can be commented out if not needed)
if(MINGW)
  target_link_libraries(app PRIVATE stdc++exp)
endif()

