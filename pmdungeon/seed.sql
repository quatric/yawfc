BEGIN TRANSACTION;
CREATE TABLE buddylist (
                pid INTEGER NOT NULL,
                buddy INTEGER NOT NULL,
                udate INTEGER NOT NULL,
                PRIMARY KEY("pid","buddy")
            );
CREATE TABLE dungeondata (
            did INTEGER NOT NULL PRIMARY KEY,
            name TEXT NOT NULL,
            direction INTEGER NOT NULL,
            udate INTEGER NOT NULL
        );
INSERT INTO "dungeondata" VALUES(0,'Test Dungeon',1,0);
INSERT INTO "dungeondata" VALUES(1,'Dubious Woods',1,0);
INSERT INTO "dungeondata" VALUES(2,'Cheery Field',1,0);
INSERT INTO "dungeondata" VALUES(3,'Sunset Crag',0,0);
INSERT INTO "dungeondata" VALUES(4,'Chocolate Cliffs',1,0);
INSERT INTO "dungeondata" VALUES(5,'Path to Treasure Valley',0,0);
INSERT INTO "dungeondata" VALUES(6,'Wildfire Highland',1,0);
INSERT INTO "dungeondata" VALUES(7,'Ruby Lakeside',0,0);
INSERT INTO "dungeondata" VALUES(8,'Rippling Seas',0,0);
INSERT INTO "dungeondata" VALUES(9,'Enigmatic Plains',1,0);
INSERT INTO "dungeondata" VALUES(10,'Bizarre Bluff',1,0);
INSERT INTO "dungeondata" VALUES(11,'Secret Islands',1,0);
INSERT INTO "dungeondata" VALUES(12,'Unown Village',1,0);
INSERT INTO "dungeondata" VALUES(13,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(14,'Marsh Valley',0,0);
INSERT INTO "dungeondata" VALUES(15,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(16,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(17,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(18,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(19,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(20,'Secret Training Grounds',1,0);
INSERT INTO "dungeondata" VALUES(21,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(22,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(23,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(24,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(25,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(26,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(27,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(28,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(29,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(30,'Mythic Magma Isle',1,0);
INSERT INTO "dungeondata" VALUES(31,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(32,'Final Sacred Peak',1,0);
INSERT INTO "dungeondata" VALUES(33,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(34,'Dubious Hill',1,0);
INSERT INTO "dungeondata" VALUES(35,'Lively Field',1,0);
INSERT INTO "dungeondata" VALUES(36,'Cloudy Crag',0,0);
INSERT INTO "dungeondata" VALUES(37,'Chocolate Isles',1,0);
INSERT INTO "dungeondata" VALUES(38,'Path to Treasure Mountain',0,0);
INSERT INTO "dungeondata" VALUES(39,'Tempest Island',0,0);
INSERT INTO "dungeondata" VALUES(40,'Jade Lakeside',0,0);
INSERT INTO "dungeondata" VALUES(41,'Storming Seas',1,0);
INSERT INTO "dungeondata" VALUES(42,'Enigmatic Swamp',1,0);
INSERT INTO "dungeondata" VALUES(43,'Bizarre Rockland',1,0);
INSERT INTO "dungeondata" VALUES(44,'Secret Plateau',1,0);
INSERT INTO "dungeondata" VALUES(45,'Unown Resort',1,0);
INSERT INTO "dungeondata" VALUES(46,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(47,'Stream Forest',0,0);
INSERT INTO "dungeondata" VALUES(48,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(49,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(50,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(51,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(52,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(53,'Secret Training Grounds',1,0);
INSERT INTO "dungeondata" VALUES(54,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(55,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(56,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(57,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(58,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(59,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(60,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(61,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(62,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(63,'Mythic Quagmire',1,0);
INSERT INTO "dungeondata" VALUES(64,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(65,'Final Lone Island',1,0);
INSERT INTO "dungeondata" VALUES(66,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(67,'Dubious Valley',1,0);
INSERT INTO "dungeondata" VALUES(68,'Sparkling Field',1,0);
INSERT INTO "dungeondata" VALUES(69,'Shady Crag',0,0);
INSERT INTO "dungeondata" VALUES(70,'Chocolate Plains',1,0);
INSERT INTO "dungeondata" VALUES(71,'Path to Treasure Island',0,0);
INSERT INTO "dungeondata" VALUES(72,'Radiant Summit',1,0);
INSERT INTO "dungeondata" VALUES(73,'Mica Lakeside',0,0);
INSERT INTO "dungeondata" VALUES(74,'Wavy Seas',1,0);
INSERT INTO "dungeondata" VALUES(75,'Enigmatic Meadow',1,0);
INSERT INTO "dungeondata" VALUES(76,'Bizarre Grove',1,0);
INSERT INTO "dungeondata" VALUES(77,'Secret Rock Ridge',1,0);
INSERT INTO "dungeondata" VALUES(78,'Unown Garden',1,0);
INSERT INTO "dungeondata" VALUES(79,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(80,'Frozen Mound',0,0);
INSERT INTO "dungeondata" VALUES(81,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(82,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(83,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(84,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(85,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(86,'Secret Training Grounds',1,0);
INSERT INTO "dungeondata" VALUES(87,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(88,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(89,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(90,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(91,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(92,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(93,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(94,'Unknown dungeon',0,0);
INSERT INTO "dungeondata" VALUES(95,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(96,'Mythic Mountain',1,0);
INSERT INTO "dungeondata" VALUES(97,'Unknown dungeon',1,0);
INSERT INTO "dungeondata" VALUES(98,'Final Cavern',1,0);
CREATE TABLE globalprofile (
                token TEXT UNIQUE,
                challenge TEXT,
                gbsr TEXT NOT NULL,
                game TEXT NOT NULL,
                userid INTEGER NOT NULL,
                profileid INTEGER NOT NULL UNIQUE,
                nick TEXT,
                uniquenick TEXT,
                email TEXT,
                firstname TEXT,
                lastname TEXT,
                icquin TEXT,
                homepage TEXT,
                zipcode TEXT,
                countrycode TEXT,
                lon TEXT,
                lat TEXT,
                loc TEXT,
                birthday TEXT,
                sex TEXT,
                pmask TEXT,
                aim TEXT,
                pic TEXT,
                occ TEXT,
                ind TEXT,
                mar TEXT,
                chc TEXT,
                i1 TEXT,
                o1 TEXT,
                conn TEXT,
                sig TEXT,
                udate INTEGER NOT NULL,
                PRIMARY KEY("gbsr","userid")
            );
CREATE TABLE profile (
                currenthash TEXT,
                pid INTEGER NOT NULL PRIMARY KEY,
                game INTEGER NOT NULL,
                lang INTEGER NOT NULL,
                email TEXT NOT NULL,
                flags INTEGER NOT NULL,
                team TEXT NOT NULL,
                devname TEXT NOT NULL,
                ccode INTEGER NOT NULL,
                scode INTEGER NOT NULL,
                unified INTEGER NOT NULL,
                udate INTEGER NOT NULL
            );
CREATE TABLE profilechange (
                pid NOT NULL PRIMARY KEY,
                team TEXT NOT NULL,
                devname TEXT NOT NULL,
                udate INTEGER NOT NULL,
                UNIQUE("team","devname")
            );
CREATE TABLE rescueaok (
            rid INTEGER NOT NULL PRIMARY KEY,
            uresp INTEGER NOT NULL,
            code INTEGER NOT NULL,
            item BLOB NOT NULL,
            pkmn BLOB NOT NULL,
            game INTEGER NOT NULL,
            lang INTEGER NOT NULL,
            team TEXT NOT NULL,
            title TEXT NOT NULL,
            message TEXT NOT NULL,
            udate INTEGER NOT NULL,
            rescuerpid INTEGER NOT NULL
        );
CREATE TABLE rescuerequest (
            pid INTEGER NOT NULL,
            rid INTEGER NOT NULL PRIMARY KEY,
            uid INTEGER NOT NULL UNIQUE,
            code INTEGER NOT NULL,
            seed INTEGER NOT NULL,
            dungeon INTEGER NOT NULL,
            floor INTEGER NOT NULL,
            game INTEGER NOT NULL,
            lang INTEGER NOT NULL,
            team TEXT NOT NULL,
            title TEXT NOT NULL,
            message TEXT NOT NULL,
            completed INTEGER NOT NULL,
            requested INTEGER NOT NULL,
            private INTEGER NOT NULL,
            udate INTEGER NOT NULL
        );
CREATE TABLE rescuethanks (
            rid INTEGER NOT NULL PRIMARY KEY,
            code INTEGER NOT NULL,
            item BLOB NOT NULL,
            title TEXT NOT NULL,
            message TEXT NOT NULL,
            claimed INTEGER NOT NULL,
            udate INTEGER NOT NULL
        );
CREATE TABLE teamdata (
            tid INTEGER NOT NULL UNIQUE,
            pid INTEGER,
            rank INTEGER NOT NULL,
            lang INTEGER NOT NULL,
            team TEXT NOT NULL,
            pkmn BLOB NOT NULL,
            private INTEGER NOT NULL,
            udate INTEGER NOT NULL
        );
CREATE TABLE wmgamelist (
                passwd TEXT NOT NULL PRIMARY KEY,
                prefix TEXT NOT NULL,
                lang TEXT NOT NULL,
                version INTEGER NOT NULL,
                udate INTEGER NOT NULL
            );
CREATE TABLE wmpasslist (
            wid INTEGER NOT NULL PRIMARY KEY,
            data BLOB NOT NULL,
            version INTEGER NOT NULL,
            prefix TEXT NOT NULL,
            udate INTEGER NOT NULL
        );
COMMIT;
