# Basic Calculator designed in Go-Lang
 I designed a basic calculator with minimal operations as of today: September Sun 07, 2025. I did struggle at first with the logic I curated; I had searched up briefly how to read user input and followed whatever syntax I saw there and just use the knowledge I gained over the course of two days. I fixed it pretty easily right after. The new syntax's I learned were as stated:
 ```go
 fmt.Scanf("%d", &<variable>)
 ```
 The program uses a **Conditonal switch statement**, provides a basic menu *(Addition,Subtraction,Multiplication, and Division)* for the users to pick from using numbers *1-4*. 
At first I had tried doing something like this once they'd pick a certain operation, for them to input two numbers:
```go
var num1, num2 int;

fmt.Scanf("%d", &num1, &num2)
```
> *I'd thought it would simply know to prompt again for the second variable, but that was just being empty-headed, idk why i thought that. But Anyway if you look through the code you'll find I just had to separately prompt for both number inputs.* Honestly *switch* seems so cool and efficient, and *&* for passing the address of a variable was pretty easy to understand without rsearching what it was when i followed the syntax from an article, i had dabbled or tried to learn rust back then when I wasn't very consistent in learning one language; i'm sure rust uses ampersand for borrowing or referencing.
