000100*================================================================
000200* PRMQS    SYMBOLIC MAP FOR MAPSET PRMQS, MAP PRMQM
000300*          (ASSEMBLED FROM mainframe/cics/PRMQS.bms)
000400*================================================================
000500 01  PRMQMI.
000600     05  FILLER                  PIC X(12).
000700     05  LINEL                   PIC S9(4) COMP.
000800     05  LINEF                   PIC X.
000900     05  LINEI                   PIC X(03).
001000     05  REGNL                   PIC S9(4) COMP.
001100     05  REGNF                   PIC X.
001200     05  REGNI                   PIC X(02).
001300     05  SUMINSL                 PIC S9(4) COMP.
001400     05  SUMINSF                 PIC X.
001500     05  SUMINSI                 PIC X(13).
001600     05  VOLXSL                  PIC S9(4) COMP.
001700     05  VOLXSF                  PIC X.
001800     05  VOLXSI                  PIC X(05).
001900     05  PCODEL                  PIC S9(4) COMP.
002000     05  PCODEF                  PIC X.
002100     05  PCODEI                  PIC X(10).
002200     05  PREML                   PIC S9(4) COMP.
002300     05  PREMF                   PIC X.
002400     05  PREMI                   PIC X(14).
002500     05  IPTL                    PIC S9(4) COMP.
002600     05  IPTF                    PIC X.
002700     05  IPTI                    PIC X(12).
002800     05  QMSGL                   PIC S9(4) COMP.
002900     05  QMSGF                   PIC X.
003000     05  QMSGI                   PIC X(60).
003100 01  PRMQMO REDEFINES PRMQMI.
003200     05  FILLER                  PIC X(12).
003300     05  FILLER                  PIC X(03).
003400     05  LINEO                   PIC X(03).
003500     05  FILLER                  PIC X(03).
003600     05  REGNO                   PIC X(02).
003700     05  FILLER                  PIC X(03).
003800     05  SUMINSO                 PIC X(13).
003900     05  FILLER                  PIC X(03).
004000     05  VOLXSO                  PIC X(05).
004100     05  FILLER                  PIC X(03).
004200     05  PCODEO                  PIC X(10).
004300     05  FILLER                  PIC X(03).
004400     05  PREMO                   PIC X(14).
004500     05  FILLER                  PIC X(03).
004600     05  IPTO                    PIC X(12).
004700     05  FILLER                  PIC X(03).
004800     05  QMSGO                   PIC X(60).
