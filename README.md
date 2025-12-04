# Distributed Lock Server

## how to use
"make" builds dependencies

"make test" runs tests

"make clean" to clean

## example usage
(in one terminal)

./lockserver 

(in another terminal)
You may spawn as many clients as you want, concurrently or not
**for reading, the file has to exist as a .txt file already
**for writing, the file does NOT have to exist, but it will be made into a .txt file
**only .txt files are supported

./client File_A READ
OR
./client File_A WRITE 5 "Hello"

The number 5 represents how many seconds the client sleeps before writing.
Interesting note, the larger sleeptime is, the less likely it is to be scheduled first if ran amongst other clients with shorter times



