#!/bin/bash

PID="$(pidof "woniu-wxpp_linux_amd64")"
if [ -n "$PID" ]; then
  echo -e "woniu-wxpp_linux_amd64 is running. can not startup again."
  exit 0
fi

SCRIPT_DIR="$(dirname "$(dirname "$0")")"
cd "$SCRIPT_DIR"
nohup ./woniu-wxpp_linux_amd64 > /dev/null 2>&1 &
echo -e "woniu-wxpp_linux_amd64 is startup."
