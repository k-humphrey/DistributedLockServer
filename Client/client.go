/*
	Client for Distributed Lock Server
	Kayla Humphrey
	11/20/25
	Purpose: requests a lock for a resource from the lock server, when the lock is aquired it will perform a simple file read or write to the resource.
*/

package main

import(
	"os"
	"fmt"
	"net"
	"time"
	"strconv"
)
func main(){
	//variables for client
	var filename, operation, sleeptime, msg string
	var builder string
	const(
		HOST = "localhost"
		PORT = "5560"
		TYPE = "tcp"
	)

	//gather command line arguments
	if(len(os.Args) < 3){errorHandler("format", nil)}

	filename = os.Args[1]
	operation = os.Args[2]
	builder = filename+" "+operation
	if(operation == "WRITE" && len(os.Args) == 5){
		sleeptime = os.Args[3]
		msg = os.Args[4]
		if(msg == "" || sleeptime == ""){errorHandler("format", nil)}
	}else if(operation != "READ" || filename == ""){
		errorHandler("format", nil)
	}
	
	//resolve tcp address
	tcpAddress, err := net.ResolveTCPAddr(TYPE, HOST+":"+PORT);
	errorHandler("connection", err)
	

	//open the tcp connection to the server
	fmt.Println("CONNECTING to lock server at", TYPE, HOST+":"+PORT)
	serverConn, err := net.DialTCP(TYPE, nil, tcpAddress)
	errorHandler("connection", err)
	defer serverConn.Close()
	
	//ask for resource (aquire lock)
	fmt.Println("REQUESTING lock for resource: ", filename)
	terminatedmsg := append([]byte(builder), 0)
	_, err = serverConn.Write(terminatedmsg)
	errorHandler("message sending", err)
	

	//receive reply (locked or unlocked)
	buffer := make([]byte, 1024)
	n, err := serverConn.Read(buffer)
	errorHandler("server reply", err)
	
	//print when the server tells us the Lock is aquired
	fmt.Println(string(buffer[:n]))

	//when unlocked: we do our stuff and finally reply to the server asking to release lock when done
	if(operation == "READ"){
		//read from resource
		data, err := os.ReadFile(filename+".txt")
		errorHandler("reading files", err)
		fmt.Println("READING value from ", filename, ": ", string(data))
	}else{
		fd, err := os.OpenFile(filename+".txt", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
		errorHandler("opening files", err)
		defer fd.Close()
		fmt.Println("Sleeping for ", sleeptime, " seconds before WRITE...")
		sleep, err := strconv.Atoi(sleeptime)
		time.Sleep(time.Duration(sleep) * time.Second)
		_, err = fd.WriteString(msg)
		fmt.Println("WRITING value to ", filename, msg)
		errorHandler("write to file", err)
	}
	//we will not check for server reply after release lock request
	fmt.Println("RELEASING lock for resource: ", filename)
	terminatedmsg = append([]byte("RELEASE LOCK"), 0)
	_, err = serverConn.Write(terminatedmsg)
	errorHandler("write to server", err)

	fmt.Println("UNLOCKED ", filename)
}

/*
	errorHandler(string describing errortype, error returned from an operation (if any))
	Simply handles printing my error messages while removing some redundant code for error handling
	If you're reading this, what do you think of this approach? I wanted to try it out.
	It has encouraged me to handle more errors because it's easier this way.
*/
func errorHandler(errorType string, e error){
	if(errorType == "format"){
		fmt.Println("ERROR: command format issue.")
		fmt.Println("EXPECTED FORMAT: filename [READ/WRITE] sleeptime(if WRITE) msg(if WRITE)")
		fmt.Println("EXAMPLE: file_A READ")
		fmt.Println("EXAMPLE: file_A WRITE 5 \"Hello, World!\"")
		os.Exit(1)
	}else if(errorType != "" && e != nil){
		fmt.Println("ERROR TYPE: ", errorType)
		fmt.Println("ERROR: ", e.Error());
		os.Exit(1);
	}
}