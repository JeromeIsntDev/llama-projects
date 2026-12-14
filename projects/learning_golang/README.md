# Project - Learn GoLang
## Description
This project is used to archive my experiences and takeaways whilst learning
GoLang. This is not a structured nor a professional project. All opinions 
here should be taken with an iota of salt.

Ramblings & Prelude
> I've heard of this a couple of times when I was learning Game Dev 
> during my early years of programming but never gave it much thought.
> Heard more of it and it's versatility during my time in University.
> Decided to try it now, since I'm currently on my break. Time for some
> language diversity in my life (and time away from C++ :P)

# Notes
## Dec 14 2026
Just finished up getting the initial main menu setup for the [game](game).
Took around 3 to 4 hours total? Was pretty insightful. Had to bring out the 
old pointer stuff from C to get the UI done properly. Will note though, some
of the errors are pretty hard to understand? Mostly just fixed it through 
intuition. Used map for the first time properly. Was surprised that new()
is also a function in Go. Some of the syntax still feels weird, especially 
with maps. Might help me with Godot since the syntax is kinda similar? 
Made me think whether the engine was inspired by "Go-dot". Would be pretty 
funny if that were the case... Anyways, good progress. Happy with what's done.
Oh and I find it incredibly bizarre that files within the same directory/folder 
all share each others defined types. A tad bit scared for pollution but 
I'll deal with it when I come across it. AAAnd one last thing. Reorganized 
the files and realized that receiver's are technically just a member function 
like C++ but instead the decleration and definition are outside; Pretty 
interesting. Okay, that's it. I lied. Spent another two hours. Did reorg
and then scene changing. I was a dunce for a good half-hour trying to 
figure out why the screen wasn't being cleared correctly. Completely 
forgetting that I am literally using ANSI cursor movement to achieve 
refresh rate. CLEARING THE ARRAY DOES NOTHING. Ok, I'm actually done this 
time. So, in summary. Created a way to "display" a frame, created a 
skeleton UI framework, and did a simple scene switcher. yippie


# AI Disclaimer & Usage
- Qwen 4 & Qwen 3 Coder (Consult & Syntax)

# Resouces
- [GeeksForGeeks](https://www.geeksforgeeks.org/go-language/go/)
