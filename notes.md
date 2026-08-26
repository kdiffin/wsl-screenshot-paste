personal notes of go stuff i learned here (not part of project docs)

- filepath is a good lib for worknig with paths in a language agnostic way. it helped here a lot. initial commits were mostly me rawdogging it using strings and assuming unix fs(filesystem).
-
- `os.Read` is a convenience on top of `os.ReadFile` that has the read type as a readonly constant.
  - os.Open is usually better as it returns an os.File (the file descriptor)
- creating an array of n bytes, then rand.Read-ing it to create a random id is a quick way of generating something somewhat random like a makeshift uuid with only stdlib.
- f (file) is a cool data type that describes an open file descriptor. and has some methods to work with it easily.
- might sound obvious, but log outputs the time and date, which is bad for regular application messages. prefer to use fprintf with an stderr instead of the writer instead.
