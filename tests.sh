#!/bin/bash 

echo "Starting Lockserver..."
./lockserver &
sleep 2
serverpid=$!
pids=()

#TWO WRITER
echo -e "\n\nTwo concurrent writers\n-------------------------------"
touch File_A.txt
./client File_A WRITE 3 "Hello, World" &
pids+=($!)
./client File_A WRITE 3 "Goodbye, World" &
pids+=($!)

#wait for all writers to be done
for pid in "${pids[@]}"; do
    wait "$pid"
done

echo -e "\n\nRESULTS: "
cat File_A.txt 
rm -f File_A.txt

#WRITER READER
echo -e "\n\nconcurrent writer and two readers\n------------------------------"
touch File_A.txt
pids=()
./client File_A WRITE 5 "Hello from the writer" &
pids+=($!)
./client File_A READ &
pids+=($!)
./client File_A READ &
pids+=($!)

for pid in "${pids[@]}"; do
    wait "$pid"
done

echo -e "\n\nRESULTS: "
cat File_A.txt
rm -f File_A.txt

echo -e "\nKilling server, Tests finished"
kill -9 $serverpid
