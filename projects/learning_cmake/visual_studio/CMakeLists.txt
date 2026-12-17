cmake_minimum_required(VERSION 3.23)

project(YourProjectName)

add_library(thing STATIC lib/thing.cpp)
target_include_directories(thing INTERFACE lib/)

add_executable(YourApp src/main.cpp)
target_link_libraries(YourApp PRIVATE thing)