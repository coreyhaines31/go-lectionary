// Package lectionary returns the Bible lessons appointed for Morning and Evening Prayer on a
// date by the 1871 revision of the 1662 Book of Common Prayer Table of Lessons.
//
// It returns references only, such as "Isaiah 9:1-7", never Bible text. It is not the Revised
// Common Lectionary. The table is embedded in the package, so lookups read no files and make
// no network calls.
//
// The package covers fixed dates and the proper lessons of the 24 fixed holy days. Sundays and
// moveable holy days have proper lessons that depend on the date of Easter; this package does
// not compute them.
//
// This is the Go version of blood-lectionary (https://github.com/coreyhaines31/blood-lectionary).
package lectionary
