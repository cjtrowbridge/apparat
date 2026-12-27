"""Select worker listener grants and browse only the requested Avahi interface.
Embedded with linux.py, sharing its rule discovery and persisted network policy.
"""
def setup_networks(db, requested):
    if db.execute("SELECT 1 FROM local_runtime WHERE key IN (?, 'bootstrap_enabled')", (KEY,)).fetchone():
        return
    choices = {} if requested == ["none"] else profiles()
    if not requested:
        with open("/dev/tty", "w") as out, open("/dev/tty") as inp:
            print("Select network interfaces for Apparat to use", file=out)
            for dev, addr in choices.values():
                print(dev, addr, file=out)
            print("Enter names for incoming Apparat connections and authenticated transit, or none for client only", file=out, flush=True)
            requested = inp.readline().split()
    if requested == ["none"]:
        rules = []
    elif requested and set(requested).issubset({dev for dev, _ in choices.values()}):
        rules = [rule for rule, (dev, _) in choices.items() if dev in requested]
    else:
        raise ValueError("Choose available network interfaces or none")
    # An operator can save another selection while the terminal prompt is open.
    db.execute("BEGIN IMMEDIATE")
    with db:
        if db.execute("SELECT 1 FROM local_runtime WHERE key IN (?, 'bootstrap_enabled')", (KEY,)).fetchone():
            return
        save(db, rules, forward=rules)


def edit_rule(db, mode, args):
    if mode=="grant" and (len(args)!=1 or args[0] not in profiles()):
        raise ValueError("Select an available network rule from api-list")
    db.execute("BEGIN IMMEDIATE")
    with db:
        if mode=="disable" and not args:
            save(db, saved(db), False)
            return
        active = set(grants(db))
        forward = active.intersection(transit(db))
        if mode=="grant":
            rules = sorted(active.union(args))
            on = True
        elif mode=="revoke" and len(args)==1:
            rules = [rule for rule in saved(db) if rule!=args[0]]
            on = enabled(db)
        else:
            raise ValueError("Expected one grant or revoke rule")
        save(db, rules, on, sorted(forward.intersection(rules)))


def transit(db):
    row = db.execute("SELECT value FROM local_runtime WHERE key='mesh_transit'").fetchone()
    return json.loads(row[0]) if row else []


# The grant lists remain authoritative. The per-listener IDs distinguish a new
# approval from one that was withdrawn between two supervisor polls.
def listener_ids(db):
    rows = dict(db.execute("SELECT key,value FROM local_runtime WHERE key IN (?, 'bootstrap_enabled','mesh_transit','listener_ids_v1')", (KEY,)))
    if rows.get("bootstrap_enabled","1") != "1":
        return {}
    def selection(key):
        items = json.loads(rows.get(key,"[]"))
        if not isinstance(items,list) or not all(isinstance(item,str) for item in items):
            raise ValueError("Invalid network selection")
        return set(items)
    incoming = selection(KEY)
    forwarding = incoming.intersection(selection("mesh_transit"))
    ids = json.loads(rows.get("listener_ids_v1","{}"))
    if not isinstance(ids,dict) or not all(isinstance(item,str) and item for item in ids.values()):
        raise ValueError("Invalid listener IDs")
    keys = {"in:"+key for key in incoming} | {"mesh:"+key for key in forwarding}
    return {key:ids.get(key,"legacy") for key in keys}


def save_listener_ids(db, rules, forward):
    previous = listener_ids(db)
    keys = {"in:"+key for key in rules} | {"mesh:"+key for key in set(rules).intersection(forward)}
    fresh = os.urandom(16).hex()
    ids = {key:previous.get(key,fresh) for key in keys}
    db.execute("INSERT OR REPLACE INTO local_runtime VALUES('listener_ids_v1',?,0)", (json.dumps(ids,sort_keys=True),))


def interfaces(db, selection=None):
    available = profiles()
    db.execute("BEGIN IMMEDIATE" if selection is not None else "BEGIN")
    with db:
        active = grants(db)
        current = saved(db)
        version = hashlib.sha256(json.dumps([active, current, transit(db), listener_ids(db)],sort_keys=True).encode()).hexdigest()
        if selection is not None:
            if selection["Revision"] != version:
                raise ValueError("Interface settings changed, reload")
            rules = sorted(set(selection["Selected"]))
            if not set(rules).issubset(set(available).union(active)):
                raise ValueError("Interface unavailable, reload")
            allowed = sorted(set(selection.get("Transit") or []))
            if not set(allowed).issubset(rules):
                raise ValueError("Transit requires a selected interface")
            save(db, rules, forward=allowed)
            return
        print(json.dumps(dict(Revision=version, Available=sorted(available), Selected=active, Transit=sorted(set(active).intersection(transit(db))))))


def multicast_active(dev, selected):
    # SIOCGIFFLAGS in the browser's network namespace. Never bind a listener.
    import fcntl
    import struct
    try:
        if socket.if_nametoindex(dev) != selected:
            return False
        with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as probe:
            info = fcntl.ioctl(probe, 0x8913, struct.pack("16s24x", os.fsencode(dev)))
        flags = struct.unpack_from("H", info, 16)[0]
        required = 0x1 | 0x1000  # IFF_UP and IFF_MULTICAST
        return flags & required == required
    except (OSError, ValueError):
        return False


def browse(dev):
    import re
    from dbus.mainloop.glib import DBusGMainLoop
    from gi.repository import GLib
    DBusGMainLoop(set_as_default=True)
    bus, server = avahi()
    selected = socket.if_nametoindex(dev)
    if not multicast_active(dev, selected):
        return
    path = server.ServiceBrowserNew(selected, -1, TYPE, "local", 0)
    browser = bus.get_object("org.freedesktop.Avahi", path)
    found = {}
    label = re.compile(r"[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?")
    loop = GLib.MainLoop()
    stopped = False
    def stop(*_):
        nonlocal stopped
        if stopped:
            return
        stopped = True
        found.clear()
        print("[]", flush=True)
        loop.quit()
    def active():
        if stopped:
            return False
        if multicast_active(dev, selected):
            return True
        stop()
        return False
    def changed(index, proto, name, kind, domain, flags, add):
        if int(index) != selected or int(proto) not in (0, 1) or int(flags) & 8:
            return
        if kind != TYPE or domain != "local" or not label.fullmatch(str(name)):
            return
        if not active():
            return
        key = str(name).lower()
        if add:
            if key in found:
                found[key][1].add(int(proto))
                return
            if len(found) >= 128:
                return
            found[key] = (str(name), {int(proto)})
        else:
            if key not in found:
                return
            found[key][1].discard(int(proto))
            if found[key][1]:
                return
            del found[key]
        print(json.dumps(sorted(entry[0] for entry in found.values())), flush=True)
    for event, add in (("ItemNew", True), ("ItemRemove", False)):
        browser.connect_to_signal(event, lambda *args, adding=add: changed(*args, adding))
    GLib.timeout_add_seconds(1, active)
    browser.connect_to_signal("Failure", stop)
    print("[]", flush=True)
    loop.run()
