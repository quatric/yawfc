import sqlite3

con = sqlite3.connect("../database/pelipper.db")

cur = con.cursor()

cur.execute(
    """
    INSERT INTO wmpasslist (wid, data, prefix, version, udate)
    VALUES (?, ?, ?, 2, 0)
""",
    (
        1,  # Put an ID (this is an unique arbitrary number to identify the wonder mail)
        b"\xB4\x12\xA1\x08\x01\xC0\x08\x8B\x10\x00\xA0\x72\x74\xB1\x74\x48\xFE", # Put the actual bytes data of the wonder mail
        "wpaj",  # The game's code lower case
    ),
)

cur.execute(
    """
    INSERT INTO wmpasslist (wid, data, prefix, version, udate)
    VALUES (?, ?, ?, 2, 0)
""",
    (
        2,  # Put an ID (this is an unique arbitrary number to identify the wonder mail)
        b"\xB4\xD1\xA0\x06\x01\x00\x09\x6B\x10\x00\x00\x60\x25\xFD\xC4\x44\xFE", # Put the actual bytes data of the wonder mail
        "wpaj",  # The game's code lower case
    ),
)

cur.execute(
    """
    INSERT INTO wmpasslist (wid, data, prefix, version, udate)
    VALUES (?, ?, ?, 2, 0)
""",
    (
        3,  # Put an ID (this is an unique arbitrary number to identify the wonder mail)
        b"\xB4\x93\xA1\x0C\x01\xC0\x0D\xCB\x10\x00\xB8\x7D\x20\x06\x71\x4C\xE6", # Put the actual bytes data of the wonder mail
        "wpaj",  # The game's code lower case
    ),
)

cur.execute(
    """
    INSERT INTO wmpasslist (wid, data, prefix, version, udate)
    VALUES (?, ?, ?, 2, 0)
""",
    (
        4,  # Put an ID (this is an unique arbitrary number to identify the wonder mail)
        b"\xB4\x12\xA1\x08\x01\xC0\x08\x8B\x10\x00\xA0\x72\x74\x2D\x74\x48\xFE", # Put the actual bytes data of the wonder mail
        "wpfj",  # The game's code lower case
    ),
)

cur.execute(
    """
    INSERT INTO wmpasslist (wid, data, prefix, version, udate)
    VALUES (?, ?, ?, 2, 0)
""",
    (
        5,  # Put an ID (this is an unique arbitrary number to identify the wonder mail)
        b"\xB4\xD1\xA0\x06\x01\x00\x09\x6B\x10\x00\x00\x60\x25\x79\xC4\x44\xFE", # Put the actual bytes data of the wonder mail
        "wpfj",  # The game's code lower case
    ),
)

cur.execute(
    """
    INSERT INTO wmpasslist (wid, data, prefix, version, udate)
    VALUES (?, ?, ?, 2, 0)
""",
    (
        6,  # Put an ID (this is an unique arbitrary number to identify the wonder mail)
        b"\xB4\x93\xA1\x0C\x01\xC0\x0D\xCB\x10\x00\xB8\x7D\x20\x82\x70\x4C\xE6", # Put the actual bytes data of the wonder mail
        "wpfj",  # The game's code lower case
    ),
)

cur.execute(
    """
    INSERT INTO wmpasslist (wid, data, prefix, version, udate)
    VALUES (?, ?, ?, 2, 0)
""",
    (
        7,  # Put an ID (this is an unique arbitrary number to identify the wonder mail)
        b"\xB4\x12\xA1\x08\x01\xC0\x08\x8B\x10\x00\xA0\x72\x74\x29\x75\x48\xFE", # Put the actual bytes data of the wonder mail
        "wphj",  # The game's code lower case
    ),
)

cur.execute(
    """
    INSERT INTO wmpasslist (wid, data, prefix, version, udate)
    VALUES (?, ?, ?, 2, 0)
""",
    (
        8,  # Put an ID (this is an unique arbitrary number to identify the wonder mail)
        b"\xB4\xD1\xA0\x06\x01\x00\x09\x6B\x10\x00\x00\x60\x25\x81\xC5\x44\xFE", # Put the actual bytes data of the wonder mail
        "wphj",  # The game's code lower case
    ),
)

cur.execute(
    """
    INSERT INTO wmpasslist (wid, data, prefix, version, udate)
    VALUES (?, ?, ?, 2, 0)
""",
    (
        9,  # Put an ID (this is an unique arbitrary number to identify the wonder mail)
        b"\xB4\x93\xA1\x0C\x01\xC0\x0D\xCB\x10\x00\xB8\x7D\x20\x8A\x71\x4C\xE6", # Put the actual bytes data of the wonder mail
        "wphj",  # The game's code lower case
    ),
)

con.commit()
con.close()
