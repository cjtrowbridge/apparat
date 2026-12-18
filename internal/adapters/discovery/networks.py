"""Collect explicit worker listener grants during unattended or terminal setup.
Embedded with linux.py, sharing its rule discovery and persisted network policy.
"""
def setup_networks(db, requested):
    if db.execute("SELECT 1 FROM local_runtime WHERE key IN (?, 'bootstrap_enabled')", (KEY,)).fetchone():
        return
    choices = profiles()
    if not requested:
        with open("/dev/tty", "w") as out, open("/dev/tty") as inp:
            print("Select network interfaces for Apparat to use", file=out)
            for dev, addr in choices.values():
                print(dev, addr, file=out)
            print("Enter space-separated names, or none for client only", file=out, flush=True)
            requested = inp.readline().split()
    if requested == ["none"]:
        save(db, [])
    elif requested and set(requested).issubset({dev for dev, _ in choices.values()}):
        save(db, [rule for rule, (dev, _) in choices.items() if dev in requested])
    else:
        raise ValueError("Choose available network interfaces or none")
