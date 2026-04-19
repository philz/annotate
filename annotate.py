#!/usr/bin/python -u
#
# Puts a timestamp before any stdin input. 
#
# Note that "python -u" disables buffering.

import sys
import datetime

while True:
  line = sys.stdin.readline()
  if line == "":
    sys.exit(0)
  sys.stdout.write(datetime.datetime.now().strftime("%Y-%m-%d %H:%M:%S.%f "))
  sys.stdout.write(line)
