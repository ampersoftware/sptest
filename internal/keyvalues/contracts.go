// Package keyvalues parses Valve KeyValues text, the format of SourceMod
// configs and gamedata files.
//
// A file is a tree of nodes. A node is either a key with a string value or a
// section holding child nodes. Keys may repeat and keep their file order;
// lookups ignore case, as in Source.
package keyvalues
