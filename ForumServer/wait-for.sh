#!/bin/bash

while [ $# -gt 0 ];do
  case "$1" in
  *:* )
    ADDR=(${ADDR[@]} $1)
    shift
    ;;

done
