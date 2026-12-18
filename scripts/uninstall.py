"""Remove only the managed Linux service while preserving installation data.
Run the service ownership checks before stopping or removing integration.
"""
import sys

if __name__=='__main__':
    sys.dont_write_bytecode = True
    from node_service import main
    sys.exit(main('remove'))
