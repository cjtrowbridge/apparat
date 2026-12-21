"""Select worker listener grants and browse only the requested Avahi interface.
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
            print("Enter names for incoming Apparat connections and authenticated transit, or none for client only", file=out, flush=True)
            requested = inp.readline().split()
    if requested == ["none"]:
        save(db, [])
    elif requested and set(requested).issubset({dev for dev, _ in choices.values()}):
        rules = [rule for rule, (dev, _) in choices.items() if dev in requested]
        save(db, rules, forward=rules)
    else:
        raise ValueError("Choose available network interfaces or none")


def transit(db):
    row = db.execute("SELECT value FROM local_runtime WHERE key='mesh_transit'").fetchone()
    return json.loads(row[0]) if row else []


def interfaces(db, selection=None):
    available = profiles()
    db.execute("BEGIN IMMEDIATE" if selection is not None else "BEGIN")
    with db:
        active = grants(db)
        current = saved(db)
        version = hashlib.sha256(json.dumps([active, current, transit(db)]).encode()).hexdigest()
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


def browse(dev):
    import re
    from dbus.mainloop.glib import DBusGMainLoop
    from gi.repository import GLib
    DBusGMainLoop(set_as_default=True)
    bus, server = avahi()
    selected = socket.if_nametoindex(dev)
    path = server.ServiceBrowserNew(selected, -1, TYPE, "local", 0)
    browser = bus.get_object("org.freedesktop.Avahi", path)
    found = {}
    label = re.compile(r"[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?")
    def changed(index, proto, name, kind, domain, flags, add):
        if int(index) != selected or int(proto) not in (0, 1) or int(flags) & 8:
            return
        if kind != TYPE or domain != "local" or not label.fullmatch(str(name)):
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
    loop = GLib.MainLoop()
    browser.connect_to_signal("Failure", lambda *_: loop.quit())
    print("[]", flush=True)
    loop.run()
