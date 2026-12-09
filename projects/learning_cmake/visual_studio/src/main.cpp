#include <iostream>
#include "thing.hpp"

int main(int argc, char* args[]){
    std::cout << "Hello from Visual Studio main.cpp!" << '\n';
    ::Hello();      //The acccessor operator '::' is there to ensure that
    return 0;       //function 'Hello()' is from Global namespace
}