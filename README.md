# WSL screenshot paste

## why build this?

this project was built because pasting images from windows to an md file in nvim was annoying as hell

before I had to:

- screenshot the file
- copy it's from the filepath from the screenshot folder
  - (takes ages to boot up the trashy GUI apps on my windows machine lol)
- do `cp <filepath> ./imgs/screenshot-<some number>.<extension>`
- mention it in the current md file im in like `![screenshot-name](./imgs/screenshot-<some number>.<extension>`

just to paste an image from windows 11 to my note in lazyvim.

i got burnt out from writing code with ai at work so i decided to write this little script in go to automate this.

now all I do is just `wslsp <file-i-want-to-paste-into>.md (or whatever really)` and it appends it to the end of the file.

## how to install on your local machine / prerequisites

- make sure the default win11 screenshot folders exist and your screenshots are saved there: `C:\Users\<user>\Pictures\Screenshots` (and conversely, `/mnt/c/users/<user(same as windows user)>/Pictures/Screenshots`).
- make sure your screenshots are saved in the default win11 format: `Screenshot YYYY-MM-DD HHMMSS.extension`
- `go install github.com/kdiffin/wsl-screenshot-paste@latest`

## features id wanna add later / stuff that's lacking

rn i dont have support for pasting directly from clipboard. 100% need that later.
I'd like to implement that using a flag. `-f` for filesystem / saved screenshots, `-c` for clipboard.

obviously a native neovim plugin. cba to code it rn. pasting to the end of the file is ok. I can just `Gdd<C-o>p`
