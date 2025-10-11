#!/bin/bash

PID="$(pidof "woniu-wxpp_linux_amd64")"
if [ -z "$PID" ]; then
  echo -e "woniu-wxpp_linux_amd64 is not running. can not shutdown again."
  exit 0
fi

kill -9 "$PID"
echo -e "woniu-wxpp_linux_amd64 is shutdown."
