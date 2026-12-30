// Quality compares the rules with a big dictionary: go run ./cmd/quality names.tsv
package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
	"strings"

	"vidminok/server/internal/names"
)

var tags = []string{"v_naz", "v_rod", "v_dav", "v_zna", "v_oru", "v_mis", "v_kly"}

func main() {
	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	filter := ""
	if len(os.Args) > 2 {
		filter = os.Args[2]
	}
	kinds := map[string]names.Kind{"fname": names.Given, "pname": names.Patronymic, "lname": names.Family}
	good, all := map[string]int{}, map[string]int{}
	wrong := map[string]map[string]string{}
	known, done := map[string]bool{}, map[string]bool{}
	for _, g := range []string{"fname m", "fname f", "pname m", "pname f", "lname m", "lname f"} {
		wrong[g] = map[string]string{}
	}
	lines := bufio.NewScanner(file)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		p := strings.Split(lines.Text(), "\t")
		if strings.Contains(p[1], ":up") || strings.Contains(p[1], ":bad") || strings.Contains(p[1], ":slang") || strings.Contains(p[1], ":abbr") || strings.Contains(p[1], ":alt") || strings.Contains(p[1], ":ns") {
			continue
		}
		g, kind := names.Male, ""
		if strings.Contains(p[1], "anim:f") {
			g = names.Female
		}
		for k := range kinds {
			if strings.Contains(p[1], ":"+k) {
				kind = k
			}
		}
		want := map[string][]string{}
		for _, f := range strings.Split(p[2], "|") {
			tag, w, _ := strings.Cut(f, "=")
			for _, t := range tags {
				if strings.Contains(tag, "anim:"+string(g)+":") && strings.Contains(tag, t) {
					want[t] = append(want[t], w)
				}
			}
		}
		group := kind + " " + string(g)
		got := names.Word(p[0], kinds[kind], g)
		id := group + " " + p[0]
		if !known[id] {
			known[id] = true
			all[group]++
		}
		if done[id] { // another reading of the same name has fitted already
			continue
		}
		bad := ""
		for i, t := range tags {
			if len(want[t]) > 0 && !slices.Contains(want[t], got[i]) {
				bad += fmt.Sprintf(" %s=%s(%s)", t, got[i], strings.Join(want[t], ","))
			}
		}
		if bad == "" {
			good[group]++
			done[id] = true
			delete(wrong[group], p[0])
		} else {
			wrong[group][p[0]] = p[0] + bad
		}
	}
	groups := []string{}
	for g := range all {
		groups = append(groups, g)
	}
	sort.Strings(groups)
	for _, g := range groups {
		fmt.Printf("%-12s %6.2f%%  %d of %d\n", g, 100*float64(good[g])/float64(all[g]), good[g], all[g])
	}
	if filter != "" {
		for _, w := range slices.Sorted(maps.Values(wrong[filter])) {
			fmt.Println(w)
		}
	}
}
