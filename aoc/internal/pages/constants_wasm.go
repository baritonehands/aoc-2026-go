package pages

import (
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day1"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day10"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day11"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day12"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day2"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day3"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day4"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day5"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day6"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day7"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day8"
	"github.com/baritonehands/aoc-2026-go/aoc/internal/solutions/day9"
)

var DayPartFns = map[int]solutions.Solution{
	1:  day1.Solution,
	2:  day2.Solution,
	3:  day3.Solution,
	4:  day4.Solution,
	5:  day5.Solution,
	6:  day6.Solution,
	7:  day7.Solution,
	8:  day8.Solution,
	9:  day9.Solution,
	10: day10.Solution,
	11: day11.Solution,
	12: day12.Solution,
}
