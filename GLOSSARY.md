# jewish-zmanim

Hebrew calendar and Jewish time-keeping: date conversion, halachic times
(zmanim), holidays, and daily-learning observances.

## Language

**Absolute day**:
The calendar's shared day count: day 1 is Monday 1 Tishri year 1, and
JDN(abs) = abs + 347997. Nearly every computation is arithmetic on this
count rather than on civil dates.
_Avoid_: JDN (an encoding of absolute day, not the concept), serial day

**Cycle**:
A daily-learning schedule identified by an ID such as `mishna-yomi` or
`daf-yomi`. A cycle produces at most one reading per date and may have a
start epoch, a fixed length, or skip days.
_Avoid_: tractate (one schedule a cycle may follow), course

**Reading**:
One cycle's result for a single date: which section, chapter, or page is
studied. A `Reading` pairs a cycle ID and name with a human-readable
details string.
_Avoid_: entry, result, lesson
