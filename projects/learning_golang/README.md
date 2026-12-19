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

## Dec 15 2026
Added proper scene swapping; used interfaces. Interfaces has sort of a 
pseudo inheritance kind of filling? I wanted to say type erasure but 
that's not really what it is. Feels similar? Can't say, haven't had 
the pleasure to do type-erasure in a long time. Also used anonymous 
functions which are practically just lambdas. Less work today cause 
I got other plans. Messed up with aider cause it provided a cover-up 
fix. Typical of AI nowadays. Funny part is when the change is what 
I had already thought of but wanted a more elegegant solution. I'll 
sit on this for a while before trying again. Might do some Godot stuff 
now instead. inb4 I never come back to this project. Okay, so quick 
look at the ANSI codes show that you can just clear a line with 
"\033[2K" so I'm just going to use. I don't see a point in adding 
padding at the back since it's a waste or memory and terminal just 
to print nothing at the back that won't even be used.

## Dec 19 2026
So I was right. I have lost all motivation to continue working on 
this project. It will likely perpetually remain in the WIP Projects 
branch until I find a reason to continue. For now, I made some 
restructuring changes based on what Qwen 4 mentioned about GoLang 
convention. The struggling a bit with the way files are accessed. 
I'll likely comeback to this once I have clearer idea on what I 
want to make; went into this with no game idea. Just something I 
wanted to try, and so there it is. 

# AI Disclaimer & Usage
- Qwen 4 & Qwen 3 Coder (Consult, Syntax & Debugging)

# Resouces
- [GeeksForGeeks](https://www.geeksforgeeks.org/go-language/go/)
