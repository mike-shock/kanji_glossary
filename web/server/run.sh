#!/bin/bash
PID=`pidof ./server`
if [ "$PID" != "" ]; then
    kill -9 $PID
fi
go run server.go
