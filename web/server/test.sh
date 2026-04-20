#!/bin/bash
LOG=./testing.log

go build server.go

PID=`pidof ./server`
if [ "$PID" != "" ]; then
    kill -9 $PID
fi
./server &
#echo $! > ./server.pid

PID=`pidof ./server`
if [ "$PID" == "" ]; then
    echo server is not running! > $LOG
    go test . -v --count=1 >> $LOG
else
    echo server is running with PID=$PID. > $LOG
    go test . -v --count=1 >> $LOG
    kill -9 $PID
fi
rm ./server

tail -n 1 $LOG
