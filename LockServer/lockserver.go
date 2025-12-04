/*
	Server for Distributed Lock Server
	Kayla Humphrey
	11/20/25
	Purpose: Manages a mapping of resouce names to resource locks
*/

package main

import(
	"net"
	"os"
	"fmt"
	"strings"
	"sync"
)

//shared global map
var(
	lockStateMap = make(map[string]*sync.RWMutex)
	accessMapMutex sync.Mutex
)

func main(){
	//variables for server
	const(
		HOST = "localhost"
		PORT = "5560"
		TYPE = "tcp"
	)
	
	//start server
	listener, err := net.Listen(TYPE, HOST+":"+PORT)
	errorHandler("server start", err)
	defer listener.Close()
	fmt.Println("Lock server started on", TYPE, HOST+":"+PORT)

	//infinate loop to accept connections and hand them off to threads
	for{
		dataConn, err := listener.Accept()
		defer dataConn.Close()
		errorHandler("client acception", err)

		//spawn goroutine to handle requests
		go handleRequests(dataConn)
	}
}

/*
	handleRequests(net.Conn passed off from listener.Accept)
	parses client input, aquires locks, and releases locks on the clients behalf
*/
func handleRequests(dataConn net.Conn){
	//get client command
	buffer := make([]byte, 1024)
	n, err := dataConn.Read(buffer)
	errorHandler("client read message", err)

	//extract resourcename and operation
	msg := string(buffer[:n])
	i := strings.Index(msg, " ") //first space in msg
	resourceName := msg[:i]
	operation := msg[i+1:n-1]

	//try to aquireLock (the blocking and waiting is naturally handled by mutexes)
	//lock map mutex to pull the mutex out or create one
	accessMapMutex.Lock()
	resourceLock, exists := lockStateMap[resourceName]
	if(!exists){
		//create new mutex
		resourceLock= &sync.RWMutex{}
		lockStateMap[resourceName] = resourceLock
	}
	accessMapMutex.Unlock()

	if(operation == "READ"){
		resourceLock.RLock()
	}else{
		resourceLock.Lock()
	}
	//if we get here, send confirmation that it's locked to the client
	msg = "LOCKED "+resourceName
	_,err = dataConn.Write([]byte(msg))
	errorHandler("write to client", err)

	//wait for the client to release the lock
	n, err = dataConn.Read(buffer)
	errorHandler("client read message", err)
	
	//when release message is recieved, release lock and end goroutine
	if(operation == "READ"){
		resourceLock.RUnlock()
	}else{
		resourceLock.Unlock()
	}

}

/*
	errorHandler(string describing errortype, error returned from an operation (if any))
	Simply handles printing my error messages while removing some redundant code for error handling
	If you're reading this, what do you think of this approach? I wanted to try it out.
	It has encouraged me to handle more errors because it's easier this way.
*/
func errorHandler(errorType string, e error){
	if(errorType != "" && e != nil){
		fmt.Println("ERROR TYPE: ", errorType)
		fmt.Println("ERROR: ", e.Error());
		os.Exit(1);
	}
}

