The ASCII Art Generator is a Go-based application designed to transform terminal-based user input into stylized ASCII art. The program processes strings provided via the command line and renders the corresponding visual output directly within the terminal interface.
Description
Developed exclusively in Go using standard packages, the project architecture consists of a main.go entry point and an ascii directory. This directory houses three banner text files—shadow.txt, standard.txt, and thinkertoy.txt—which contain the pre-configured ASCII character templates. These templates follow the order of the ASCII table and provide distinct visual styles for every printable character. The ascii folder also contains asciiart.go and filereader.go, which manage the core logic for reading banner files and rendering the final output.
How It Works
To operate the program, initiate a terminal session within the project directory and execute the following command: go run . [flag] [input] (you may use main.go instead of the dot).
Users can specify visual styles using optional flags: -t for the Thinkertoy style and -s for the Shadow style; if no flag is provided, the Standard style is used by default. Input strings can be wrapped in double quotes or provided as raw text, though raw text requires escaping all bash special characters. The generator supports various formatting escapes:
\n: Displays text on separate lines.
\t: Inserts horizontal tabs.
\v, \f, \r, \b, and DEL: Handle vertical tabs, form feeds, carriage returns, backspaces, and deletions, respectively.
If the command is executed with a single unquoted input, the program will attempt to process it; otherwise, it will trigger an error message for invalid usage.
Credits
