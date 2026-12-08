// Code generated from the SourcePawn 1.12 opcode list. DO NOT EDIT.

package vm

const (
	opNONE                = 0
	opLOAD_PRI            = 1
	opLOAD_ALT            = 2
	opLOAD_S_PRI          = 3
	opLOAD_S_ALT          = 4
	opLREF_PRI            = 5
	opLREF_ALT            = 6
	opLREF_S_PRI          = 7
	opLREF_S_ALT          = 8
	opLOAD_I              = 9
	opLODB_I              = 10
	opCONST_PRI           = 11
	opCONST_ALT           = 12
	opADDR_PRI            = 13
	opADDR_ALT            = 14
	opSTOR_PRI            = 15
	opSTOR_ALT            = 16
	opSTOR_S_PRI          = 17
	opSTOR_S_ALT          = 18
	opSREF_PRI            = 19
	opSREF_ALT            = 20
	opSREF_S_PRI          = 21
	opSREF_S_ALT          = 22
	opSTOR_I              = 23
	opSTRB_I              = 24
	opLIDX                = 25
	opLIDX_B              = 26
	opIDXADDR             = 27
	opIDXADDR_B           = 28
	opALIGN_PRI           = 29
	opALIGN_ALT           = 30
	opLCTRL               = 31
	opSCTRL               = 32
	opMOVE_PRI            = 33
	opMOVE_ALT            = 34
	opXCHG                = 35
	opPUSH_PRI            = 36
	opPUSH_ALT            = 37
	opPUSH_R              = 38
	opPUSH_C              = 39
	opPUSH                = 40
	opPUSH_S              = 41
	opPOP_PRI             = 42
	opPOP_ALT             = 43
	opSTACK               = 44
	opHEAP                = 45
	opPROC                = 46
	opRET                 = 47
	opRETN                = 48
	opCALL                = 49
	opCALL_PRI            = 50
	opJUMP                = 51
	opJREL                = 52
	opJZER                = 53
	opJNZ                 = 54
	opJEQ                 = 55
	opJNEQ                = 56
	opJLESS               = 57
	opJLEQ                = 58
	opJGRTR               = 59
	opJGEQ                = 60
	opJSLESS              = 61
	opJSLEQ               = 62
	opJSGRTR              = 63
	opJSGEQ               = 64
	opSHL                 = 65
	opSHR                 = 66
	opSSHR                = 67
	opSHL_C_PRI           = 68
	opSHL_C_ALT           = 69
	opSHR_C_PRI           = 70
	opSHR_C_ALT           = 71
	opSMUL                = 72
	opSDIV                = 73
	opSDIV_ALT            = 74
	opUMUL                = 75
	opUDIV                = 76
	opUDIV_ALT            = 77
	opADD                 = 78
	opSUB                 = 79
	opSUB_ALT             = 80
	opAND                 = 81
	opOR                  = 82
	opXOR                 = 83
	opNOT                 = 84
	opNEG                 = 85
	opINVERT              = 86
	opADD_C               = 87
	opSMUL_C              = 88
	opZERO_PRI            = 89
	opZERO_ALT            = 90
	opZERO                = 91
	opZERO_S              = 92
	opSIGN_PRI            = 93
	opSIGN_ALT            = 94
	opEQ                  = 95
	opNEQ                 = 96
	opLESS                = 97
	opLEQ                 = 98
	opGRTR                = 99
	opGEQ                 = 100
	opSLESS               = 101
	opSLEQ                = 102
	opSGRTR               = 103
	opSGEQ                = 104
	opEQ_C_PRI            = 105
	opEQ_C_ALT            = 106
	opINC_PRI             = 107
	opINC_ALT             = 108
	opINC                 = 109
	opINC_S               = 110
	opINC_I               = 111
	opDEC_PRI             = 112
	opDEC_ALT             = 113
	opDEC                 = 114
	opDEC_S               = 115
	opDEC_I               = 116
	opMOVS                = 117
	opCMPS                = 118
	opFILL                = 119
	opHALT                = 120
	opBOUNDS              = 121
	opSYSREQ_PRI          = 122
	opSYSREQ_C            = 123
	opFILE                = 124
	opLINE                = 125
	opSYMBOL              = 126
	opSRANGE              = 127
	opJUMP_PRI            = 128
	opSWITCH              = 129
	opCASETBL             = 130
	opSWAP_PRI            = 131
	opSWAP_ALT            = 132
	opPUSH_ADR            = 133
	opNOP                 = 134
	opSYSREQ_N            = 135
	opSYMTAG              = 136
	opBREAK               = 137
	opPUSH2_C             = 138
	opPUSH2               = 139
	opPUSH2_S             = 140
	opPUSH2_ADR           = 141
	opPUSH3_C             = 142
	opPUSH3               = 143
	opPUSH3_S             = 144
	opPUSH3_ADR           = 145
	opPUSH4_C             = 146
	opPUSH4               = 147
	opPUSH4_S             = 148
	opPUSH4_ADR           = 149
	opPUSH5_C             = 150
	opPUSH5               = 151
	opPUSH5_S             = 152
	opPUSH5_ADR           = 153
	opLOAD_BOTH           = 154
	opLOAD_S_BOTH         = 155
	opCONST               = 156
	opCONST_S             = 157
	opSYSREQ_D            = 158
	opSYSREQ_ND           = 159
	opTRACKER_PUSH_C      = 160
	opTRACKER_POP_SETHEAP = 161
	opGENARRAY            = 162
	opGENARRAY_Z          = 163
	opSTRADJUST_PRI       = 164
	opSTKADJUST           = 165
	opENDPROC             = 166
	opLDGFN_PRI           = 167
	opREBASE              = 168
	opINITARRAY_PRI       = 169
	opINITARRAY_ALT       = 170
	opHEAP_SAVE           = 171
	opHEAP_RESTORE        = 172
	opFIRST_FAKE          = 173
	opFABS                = 174
	opFLOAT               = 175
	opFLOATADD            = 176
	opFLOATSUB            = 177
	opFLOATMUL            = 178
	opFLOATDIV            = 179
	opRND_TO_NEAREST      = 180
	opRND_TO_FLOOR        = 181
	opRND_TO_CEIL         = 182
	opRND_TO_ZERO         = 183
	opFLOATCMP            = 184
	opFLOAT_GT            = 185
	opFLOAT_GE            = 186
	opFLOAT_LT            = 187
	opFLOAT_LE            = 188
	opFLOAT_NE            = 189
	opFLOAT_EQ            = 190
	opFLOAT_NOT           = 191
)

var opNames = [...]string{
	"none",
	"load.pri",
	"load.alt",
	"load.s.pri",
	"load.s.alt",
	"lref.pri",
	"lref.alt",
	"lref.s.pri",
	"lref.s.alt",
	"load.i",
	"lodb.i",
	"const.pri",
	"const.alt",
	"addr.pri",
	"addr.alt",
	"stor.pri",
	"stor.alt",
	"stor.s.pri",
	"stor.s.alt",
	"sref.pri",
	"sref.alt",
	"sref.s.pri",
	"sref.s.alt",
	"stor.i",
	"strb.i",
	"lidx",
	"lidx.b",
	"idxaddr",
	"idxaddr.b",
	"align.pri",
	"align.alt",
	"lctrl",
	"sctrl",
	"move.pri",
	"move.alt",
	"xchg",
	"push.pri",
	"push.alt",
	"push.r",
	"push.c",
	"push",
	"push.s",
	"pop.pri",
	"pop.alt",
	"stack",
	"heap",
	"proc",
	"ret",
	"retn",
	"call",
	"call.pri",
	"jump",
	"jrel",
	"jzer",
	"jnz",
	"jeq",
	"jneq",
	"jless",
	"jleq",
	"jgrtr",
	"jgeq",
	"jsless",
	"jsleq",
	"jsgrtr",
	"jsgeq",
	"shl",
	"shr",
	"sshr",
	"shl.c.pri",
	"shl.c.alt",
	"shr.c.pri",
	"shr.c.alt",
	"smul",
	"sdiv",
	"sdiv.alt",
	"umul",
	"udiv",
	"udiv.alt",
	"add",
	"sub",
	"sub.alt",
	"and",
	"or",
	"xor",
	"not",
	"neg",
	"invert",
	"add.c",
	"smul.c",
	"zero.pri",
	"zero.alt",
	"zero",
	"zero.s",
	"sign.pri",
	"sign.alt",
	"eq",
	"neq",
	"less",
	"leq",
	"grtr",
	"geq",
	"sless",
	"sleq",
	"sgrtr",
	"sgeq",
	"eq.c.pri",
	"eq.c.alt",
	"inc.pri",
	"inc.alt",
	"inc",
	"inc.s",
	"inc.i",
	"dec.pri",
	"dec.alt",
	"dec",
	"dec.s",
	"dec.i",
	"movs",
	"cmps",
	"fill",
	"halt",
	"bounds",
	"sysreq.pri",
	"sysreq.c",
	"file",
	"line",
	"symbol",
	"srange",
	"jump.pri",
	"switch",
	"casetbl",
	"swap.pri",
	"swap.alt",
	"push.adr",
	"nop",
	"sysreq.n",
	"symtag",
	"break",
	"push2.c",
	"push2",
	"push2.s",
	"push2.adr",
	"push3.c",
	"push3",
	"push3.s",
	"push3.adr",
	"push4.c",
	"push4",
	"push4.s",
	"push4.adr",
	"push5.c",
	"push5",
	"push5.s",
	"push5.adr",
	"load.both",
	"load.s.both",
	"const",
	"const.s",
	"sysreq.d",
	"sysreq.nd",
	"trk.push.c",
	"trk.pop",
	"genarray",
	"genarray.z",
	"stradjust.pri",
	"stackadjust",
	"endproc",
	"ldgfn.pri",
	"rebase",
	"initarray.pri",
	"initarray.alt",
	"heap.save",
	"heap.restore",
	"firstfake",
	"fabs",
	"float",
	"float.add",
	"float.sub",
	"float.mul",
	"float.div",
	"round",
	"floor",
	"ceil",
	"rndtozero",
	"float.cmp",
	"float.gt",
	"float.ge",
	"float.lt",
	"float.le",
	"float.ne",
	"float.eq",
	"float.not",
}
