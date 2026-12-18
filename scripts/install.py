"""Run the Apparat Linux install lifecycle operation.
The shared implementation owns preflight, integrity checks and staging.
"""
import sys

if __name__=='__main__':
    sys.dont_write_bytecode = True
    from node_lifecycle import run
    sys.exit(run('install'))
