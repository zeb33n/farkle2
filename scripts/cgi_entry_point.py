#!/usr/bin/python3

import subprocess, os

subprocess.run(["./farkle2", "cgi"], env=os.environ)
