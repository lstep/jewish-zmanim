// Package geo provides a lookup table of world cities (capitals, major
// cities, admin seats, and Jewish-community hubs) with coordinates and
// IANA timezones, generated from GeoNames (CC-BY 4.0).
package geo

import (
	"fmt"
	"sort"
	"strings"
)

// extra holds cities absent from the GeoNames cities15000 extract
// (below the population threshold or not an admin seat): mostly
// mid-size Israeli towns and major diaspora Jewish communities.
var extra = []City{
	// --- Israel (Asia/Jerusalem unless noted) ---
	{"Tiberias", "Tiberias", "IL", "Israel", 32.7977, 35.5303, "Asia/Jerusalem", 43000, ""},
	{"Safed", "Safed", "IL", "Israel", 32.9644, 35.4983, "Asia/Jerusalem", 28000, ""},
	{"Kiryat Shmona", "Kiryat Shmona", "IL", "Israel", 33.2051, 35.5773, "Asia/Jerusalem", 21000, ""},
	{"Eilat", "Eilat", "IL", "Israel", 29.5577, 34.9519, "Asia/Jerusalem", 50000, ""},
	{"Arad", "Arad", "IL", "Israel", 31.2603, 35.2198, "Asia/Jerusalem", 25000, ""},
	{"Kiryat Gat", "Kiryat Gat", "IL", "Israel", 31.6133, 34.7644, "Asia/Jerusalem", 55000, ""},
	{"Migdal HaEmek", "Migdal HaEmek", "IL", "Israel", 32.6896, 35.1947, "Asia/Jerusalem", 23000, ""},
	{"Nahariya", "Nahariya", "IL", "Israel", 33.0086, 35.0958, "Asia/Jerusalem", 60000, ""},
	{"Kfar Saba", "Kfar Saba", "IL", "Israel", 32.1806, 34.9107, "Asia/Jerusalem", 105000, ""},
	{"Hod Hasharon", "Hod Hasharon", "IL", "Israel", 32.1547, 34.8002, "Asia/Jerusalem", 46000, ""},
	{"Ra'anana", "Ra'anana", "IL", "Israel", 32.1848, 34.8726, "Asia/Jerusalem", 72000, ""},
	{"Ness Ziona", "Ness Ziona", "IL", "Israel", 31.9733, 34.7658, "Asia/Jerusalem", 27000, ""},
	{"Kiryat Ono", "Kiryat Ono", "IL", "Israel", 32.0496, 34.8389, "Asia/Jerusalem", 24000, ""},
	{"Giv'atayim", "Givatayim", "IL", "Israel", 32.0718, 34.8141, "Asia/Jerusalem", 58000, ""},
	{"Ramat HaSharon", "Ramat HaSharon", "IL", "Israel", 32.1405, 34.8403, "Asia/Jerusalem", 46000, ""},
	{"Kiryat Bialik", "Kiryat Bialik", "IL", "Israel", 32.8351, 34.9823, "Asia/Jerusalem", 43000, ""},
	{"Kiryat Ata", "Kiryat Ata", "IL", "Israel", 32.8184, 34.9879, "Asia/Jerusalem", 57000, ""},
	{"Kiryat Yam", "Kiryat Yam", "IL", "Israel", 32.8245, 34.9943, "Asia/Jerusalem", 40000, ""},
	{"Or Akiva", "Or Akiva", "IL", "Israel", 32.5632, 34.9502, "Asia/Jerusalem", 30000, ""},
	{"Yavne", "Yavne", "IL", "Israel", 31.8917, 34.7447, "Asia/Jerusalem", 45000, ""},
	{"Modi'in", "Modi'in", "IL", "Israel", 31.8897, 35.0016, "Asia/Jerusalem", 95000, ""},
	{"El'ad", "El'ad", "IL", "Israel", 32.0539, 34.9484, "Asia/Jerusalem", 37000, ""},
	{"Shoham", "Shoham", "IL", "Israel", 31.9733, 34.9692, "Asia/Jerusalem", 25000, ""},
	{"Ma'ale Adumim", "Ma'ale Adumim", "IL", "Israel", 31.7783, 35.2694, "Asia/Jerusalem", 37000, ""},
	{"Ma'ale Iron", "Ma'ale Iron", "IL", "Israel", 32.2659, 34.9635, "Asia/Jerusalem", 21000, ""},
	{"Kadima-Zoran", "Kadima-Zoran", "IL", "Israel", 32.3089, 34.8881, "Asia/Jerusalem", 45000, ""},
	{"Kfar Yona", "Kfar Yona", "IL", "Israel", 32.2917, 34.8994, "Asia/Jerusalem", 25000, ""},
	{"Even Yehuda", "Even Yehuda", "IL", "Israel", 32.3317, 34.8714, "Asia/Jerusalem", 37000, ""},
	{"Or Yehuda", "Or Yehuda", "IL", "Israel", 31.8756, 34.8870, "Asia/Jerusalem", 35000, ""},
	{"Beit Dagan", "Beit Dagan", "IL", "Israel", 32.0167, 34.8167, "Asia/Jerusalem", 33000, ""},
	{"Gedera", "Gedera", "IL", "Israel", 31.7917, 34.7861, "Asia/Jerusalem", 27000, ""},
	{"Kiryat Malakhi", "Kiryat Malakhi", "IL", "Israel", 31.9048, 34.8007, "Asia/Jerusalem", 22000, ""},
	{"Dimona", "Dimona", "IL", "Israel", 31.0669, 35.0231, "Asia/Jerusalem", 34000, ""},
	{"Sderot", "Sderot", "IL", "Israel", 31.5378, 34.5819, "Asia/Jerusalem", 26000, ""},
	{"Netivot", "Netivot", "IL", "Israel", 31.4594, 34.5981, "Asia/Jerusalem", 25000, ""},
	{"Ofakim", "Ofakim", "IL", "Israel", 31.3250, 34.6200, "Asia/Jerusalem", 29000, ""},
	{"Acre", "Acre", "IL", "Israel", 32.9278, 35.0838, "Asia/Jerusalem", 46000, ""},
	{"Karmiel", "Karmiel", "IL", "Israel", 32.9131, 35.2812, "Asia/Jerusalem", 46000, ""},
	{"Ma'alot-Tarshiha", "Ma'alot-Tarshiha", "IL", "Israel", 33.0158, 35.2525, "Asia/Jerusalem", 22000, ""},
	{"Afula", "Afula", "IL", "Israel", 32.6097, 35.2881, "Asia/Jerusalem", 17000, ""},
	{"Beit She'an", "Beit She'an", "IL", "Israel", 32.4975, 35.4986, "Asia/Jerusalem", 17000, ""},
	{"Kfar Tavor", "Kfar Tavor", "IL", "Israel", 32.7106, 35.3042, "Asia/Jerusalem", 10000, ""},
	{"Yokneam Ilit", "Yokneam Ilit", "IL", "Israel", 32.6144, 35.0989, "Asia/Jerusalem", 22000, ""},
	{"Tirat Carmel", "Tirat Carmel", "IL", "Israel", 32.7886, 34.9825, "Asia/Jerusalem", 28000, ""},
	{"Kiryat Tivon", "Kiryat Tivon", "IL", "Israel", 32.7044, 35.5228, "Asia/Jerusalem", 22000, ""},
	{"Giv'at Shmuel", "Giv'at Shmuel", "IL", "Israel", 32.0889, 34.8583, "Asia/Jerusalem", 14000, ""},
	{"Umm al-Fahm", "Umm al-Fahm", "IL", "Israel", 32.5142, 35.1497, "Asia/Jerusalem", 55000, ""},
	{"Sakhnin", "Sakhnin", "IL", "Israel", 32.8687, 35.4993, "Asia/Jerusalem", 13000, ""},
	{"Tamra", "Tamra", "IL", "Israel", 32.8597, 35.4579, "Asia/Jerusalem", 10000, ""},
	{"Shefa-Amr", "Shefa-Amr", "IL", "Israel", 32.8514, 35.2914, "Asia/Jerusalem", 10000, ""},
	{"Tayibe", "Tayibe", "IL", "Israel", 32.2850, 35.2556, "Asia/Jerusalem", 40000, ""},
	{"Qalqilya", "Qalqilya", "IL", "Israel", 32.1944, 34.9694, "Asia/Jerusalem", 47000, ""},
	{"Tekoa", "Tekoa", "IL", "Israel", 31.6267, 35.2439, "Asia/Jerusalem", 5000, ""},
	{"Efrat", "Efrat", "IL", "Israel", 31.6944, 35.0956, "Asia/Jerusalem", 7000, ""},
	{"Zichron Yaakov", "Zichron Yaakov", "IL", "Israel", 32.5756, 34.9578, "Asia/Jerusalem", 12000, ""},
	{"Pardes Hanna", "Pardes Hanna", "IL", "Israel", 32.4892, 34.9712, "Asia/Jerusalem", 12000, ""},
	{"Caesarea", "Caesarea", "IL", "Israel", 32.4978, 34.8964, "Asia/Jerusalem", 5000, ""},
	{"Omer", "Omer", "IL", "Israel", 30.9478, 34.7225, "Asia/Jerusalem", 7000, ""},
	{"Lehavim", "Lehavim", "IL", "Israel", 31.4047, 34.9028, "Asia/Jerusalem", 9000, ""},
	{"Rahat", "Rahat", "IL", "Israel", 31.3975, 34.7614, "Asia/Jerusalem", 24000, ""},
	{"Ar'ara", "Ar'ara", "IL", "Israel", 32.3328, 35.1619, "Asia/Jerusalem", 25000, ""},
	{"Karnei Shomron", "Karnei Shomron", "IL", "Israel", 32.1478, 35.1503, "Asia/Jerusalem", 7000, ""},
	{"Tefua", "Tefua", "IL", "Israel", 32.6944, 35.2583, "Asia/Jerusalem", 14000, ""},
	{"Ramallah", "Ramallah", "PS", "Palestinian Territory", 31.8980, 35.2036, "Asia/Hebron", 38000, ""},
	// --- US diaspora hubs (America/New_York) ---
	{"New Square", "New Square", "US", "United States", 41.13920, -74.07750, "America/New_York", 9000, "NY"},
	{"Beitar Illit", "Beitar Illit", "IL", "Israel", 31.69270, 35.11380, "Asia/Jerusalem", 50000, ""},
	{"Kiryas Joel", "Kiryas Joel", "US", "United States", 41.38970, -74.31390, "America/New_York", 28000, "NY"},
	{"Monsey", "Monsey", "US", "United States", 41.11470, -74.06870, "America/New_York", 17000, "NY"},
	{"South Fallsburg", "South Fallsburg", "US", "United States", 41.68690, -74.60280, "America/New_York", 8000, "NY"},
	{"Teaneck", "Teaneck", "US", "United States", 40.89750, -74.01170, "America/New_York", 40000, "NJ"},
	{"Englewood", "Englewood", "US", "United States", 40.89740, -74.03150, "America/New_York", 28000, "NJ"},
	{"Passaic", "Passaic", "US", "United States", 40.85390, -74.10760, "America/New_York", 69000, "NJ"},
	{"Lakewood", "Lakewood NJ", "US", "United States", 40.09700, -74.21300, "America/New_York", 55000, "NJ"},
	{"Deal", "Deal", "US", "United States", 40.37890, -74.10290, "America/New_York", 15000, "NJ"},
	{"Cedarhurst", "Cedarhurst", "US", "United States", 40.62530, -73.70580, "America/New_York", 7000, "NY"},
	{"Lawrence", "Lawrence", "US", "United States", 40.61900, -73.72800, "America/New_York", 8000, "NY"},
}

// aliases maps common alternate spellings to canonical city names or
// ASCII forms as they appear in the table.
var aliases = map[string]string{
	// Israeli cities (common romanizations)
	"tzfat": "Safed", "tsfat": "Safed", "tsefat": "Safed", "sefad": "Safed",
	"tverya": "Tiberias", "teverya": "Tiberias", "teveria": "Tiberias",
	"beit shemesh": "Bet Shemesh", "beith shemesh": "Bet Shemesh",
	"petah tikva": "Petah Tiqva", "petah tiqva": "Petah Tiqva", "petah tiqwa": "Petah Tiqva",
	"rehovot": "Rehovot", "holon": "Holon",
	"beer sheva": "Beersheba", "beersheva": "Beersheba", "be'er sheva": "Beersheba",
	"kiryat gat": "Kiryat Gat", "qiryat gat": "Kiryat Gat",
	"rishon lezion": "Rishon LeTsiyyon", "rishon leziyyon": "Rishon LeTsiyyon",
	"netanyah": "Netanya", "nahariya": "Nahariya", "nahariyya": "Nahariya",
	"modiin": "Modi'in", "modi'in": "Modi'in",
	"migdal ha'emek": "Migdal HaEmek",
	"um al fahm":     "Umm al-Fahm", "umelfahm": "Umm al-Fahm", "umm el fahm": "Umm al-Fahm",
	"sakhnin": "Sakhnin",
	"tfuah":   "Tefua", "tekoa": "Tekoa",
	"kiryat shmona": "Kiryat Shmona", "kiryat shmons": "Kiryat Shmona", "qiryat shmona": "Kiryat Shmona",
	"acre": "Acre", "akko": "Acre",
	"ashqelon": "Ashkelon", "ashdod": "Ashdod",
	"hadera": "Hadera", "ẖadera": "Hadera",
	"kiryat ata": "Kiryat Ata", "qiryat ata": "Kiryat Ata",
	"kiryat bialik": "Kiryat Bialik", "qiryat bialik": "Kiryat Bialik",
	"kiryat yam": "Kiryat Yam", "qiryat yam": "Kiryat Yam",
	"kiryat ono":     "Kiryat Ono",
	"kiryat motzkin": "Karmiel", "qiryat motsqin": "Karmiel",
	"givatayim": "Giv'atayim", "giv'atayim": "Giv'atayim",
	"givat shmuel": "Giv'at Shmuel", "givat shmu'el": "Giv'at Shmuel", "giv'at shmu'el": "Giv'at Shmuel",
	"el'ad": "El'ad", "elad": "El'ad", "shoham": "Shoham",
	"ma'ale iron": "Ma'ale Iron", "maale iron": "Ma'ale Iron",
	"ariel": "Ariel", "kadima zoran": "Kadima-Zoran",
	"kfar yonah": "Kfar Yona", "kfar yona": "Kfar Yona",
	"yavne": "Yavne", "yavneh": "Yavne", "yavné": "Yavne",
	"eilat": "Eilat", "elat": "Eilat",
	"raanana": "Ra'anana", "ramat hasharon": "Ramat HaSharon",
	// Diaspora hubs and common variants
	"nyc": "New York", "new york city": "New York",
	"kiryas joel": "Kiryas Joel", "kiryas yoele": "Kiryas Joel",
	"monsey": "Monsey", "south fallsburg": "South Fallsburg",
	"teaneck": "Teaneck", "englewood": "Englewood", "passaic": "Passaic",
	"lakewood nj": "Lakewood NJ",
	"new square":  "New Square", "beitar illit": "Beitar Illit",
	"borough park": "New York", "boro park": "New York", "williamburg": "New York",
	"stamford hill": "London", "golders green": "London",
	"hampstead garden suburb": "London",
	"antwerp":                 "Antwerp", "antwerpen": "Antwerp",
	"tel aviv-yafo": "Tel Aviv", "tel-aviv": "Tel Aviv",
	"haifa": "Haifa", "jerusalem": "Jerusalem",
	"west bank": "Ramallah",
	"gaza":      "Gaza",
	// Country/region qualifiers handled separately; these are city names
	"washington dc": "Washington", "washington d.c.": "Washington",
	"washington, dc": "Washington",
	"buenos aires":   "Buenos Aires", "cdmx": "Mexico City",
	"saigon": "Ho Chi Minh City", "bombay": "Mumbai", "madras": "Chennai",
	"calcutta": "Kolkata", "peking": "Beijing", "rangoon": "Yangon",
	"constantinople": "Istanbul",
}

var countryAliases = map[string]string{
	"usa": "US", "u.s.": "US", "u.s.a.": "US", "united states of america": "US",
	"uk": "GB", "u.k.": "GB", "great britain": "GB",
	"uae": "AE", "holland": "NL", "south korea": "KR", "republic of korea": "KR",
	"ivory coast": "CI", "czech republic": "CZ", "czechia": "CZ",
	"russia": "RU", "russian federation": "RU", "iran": "IR",
	"viet nam": "VN", "laos": "LA", "bolivia": "BO", "venezuela": "VE",
	"tanzania": "TZ", "moldova": "MD", "brunei": "BN", "bahamas": "BS",
	"gambia": "GM", "macedonia": "MK", "swaziland": "SZ", "palestinian territories": "PS",
	"west bank": "PS", "gaza strip": "PS", "state of palestine": "PS",
}

// normalize lowercases, trims, collapses whitespace, and unifies quotes.
func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "’", "'")
	s = strings.ReplaceAll(s, "‘", "'")
	return strings.Join(strings.Fields(s), " ")
}

// Lookup resolves a city query to a City. The query may be "Paris",
// "Paris, FR", or "Paris, France". It returns the city plus a notice
// when disambiguation picked the most populous candidate.
func Lookup(query string) (City, string, error) {
	q := normalize(query)
	if q == "" {
		return City{}, "", fmt.Errorf("empty city name")
	}
	cc := ""
	// Split an optional trailing ", qualifier" country/region suffix.
	if i := strings.LastIndex(q, ","); i >= 0 {
		tail := normalize(q[i+1:])
		if isCountryQualifier(tail) {
			cc = resolveCountry(tail)
			q = normalize(q[:i])
		}
	}
	if a, ok := aliases[q]; ok {
		q = normalize(a)
	}
	if q == "" {
		return City{}, "", fmt.Errorf("empty city name")
	}
	matches := matchCities(q, cc, "", false)
	if len(matches) == 0 {
		// word-boundary prefix fallback: "modi'in" -> "modi'in makkabbim re'ut"
		matches = matchCities(q, cc, "", true)
	}
	if len(matches) == 0 && cc != "" {
		// The qualifier may be a region (e.g. "Lakewood, NJ") rather
		// than a country code: retry interpreting it as a region.
		matches = matchCities(q, "", cc, false)
		if len(matches) == 0 {
			matches = matchCities(q, "", cc, true)
		}
	}
	if len(matches) == 0 {
		return City{}, "", fmt.Errorf("no city found matching %q (try 'zmanim cities %s' to search)", query, q)
	}
	sort.Slice(matches, func(i, j int) bool { return matches[i].Pop > matches[j].Pop })
	if len(matches) == 1 {
		return matches[0], "", nil
	}
	// Auto-resolve when one candidate dominates by population.
	if matches[0].Pop >= 10*matches[1].Pop && matches[0].Pop > 0 {
		var alts []string
		for _, m := range matches[1:] {
			if len(alts) >= 4 {
				break
			}
			alts = append(alts, cityLabel(m))
		}
		return matches[0], fmt.Sprintf("matched %s (%s); also found: %s", cityLabel(matches[0]), matches[0].Country, strings.Join(alts, "; ")), nil
	}
	var cands []string
	for _, m := range matches {
		if len(cands) >= 8 {
			break
		}
		cands = append(cands, cityLabel(m))
	}
	return City{}, "", fmt.Errorf("ambiguous city %q — did you mean one of: %s (add a qualifier, e.g. %q)", query, strings.Join(cands, "; "), suggestQualifier(matches))
}

// suggestQualifier returns a query suffix that uniquely picks one of the
// ambiguous candidates: a region for same-country duplicates, else a
// country code.
func suggestQualifier(matches []City) string {
	for _, c := range matches {
		if c.Region != "" {
			return c.Name + " " + c.Region
		}
	}
	return matches[0].Name + ", " + matches[0].CC
}

// cityLabel renders "Name, Region, CC" (or "Name, CC" without a region).
func cityLabel(c City) string {
	if c.Region != "" {
		return fmt.Sprintf("%s, %s, %s", c.Name, c.Region, c.CC)
	}
	return fmt.Sprintf("%s, %s", c.Name, c.CC)
}

// matchCities returns cities whose name, ASCII form, or "Name Region"
// form equals q (or starts with q+" " when prefix is true), filtered by
// country code and/or region.
func matchCities(q, cc, region string, prefix bool) []City {
	var out []City
	match := func(c City) {
		if !countryMatch(c, cc) || !regionMatch(c, region) {
			return
		}
		cands := []string{c.Name, c.ASCII}
		if c.Region != "" {
			cands = append(cands, c.Name+" "+c.Region)
		}
		for _, cand := range cands {
			n := normalize(cand)
			if n == q || (prefix && strings.HasPrefix(n, q+" ")) {
				out = append(out, c)
				return
			}
		}
	}
	for _, c := range cities {
		match(c)
	}
	for _, c := range extra {
		match(c)
	}
	return out
}

func countryMatch(c City, cc string) bool {
	if cc == "" {
		return true
	}
	return strings.EqualFold(c.CC, cc)
}

func regionMatch(c City, region string) bool {
	if region == "" {
		return true
	}
	return strings.EqualFold(c.Region, region)
}

func isCountryQualifier(s string) bool {
	if len(s) == 2 {
		return true
	}
	return resolveCountry(s) != ""
}

func resolveCountry(s string) string {
	if a, ok := countryAliases[s]; ok {
		return a
	}
	if len(s) == 2 {
		return strings.ToUpper(s)
	}
	for _, c := range cities {
		if normalize(c.Country) == s {
			return c.CC
		}
	}
	return ""
}

// Search returns up to limit cities whose name, ASCII form, or country
// contains the query substring, sorted by population descending.
func Search(query string, limit int) []City {
	q := normalize(query)
	var out []City
	for _, c := range cities {
		if strings.Contains(normalize(c.Name), q) ||
			strings.Contains(normalize(c.ASCII), q) ||
			strings.Contains(normalize(c.Country), q) ||
			strings.Contains(normalize(c.Region), q) ||
			strings.EqualFold(c.CC, q) {
			out = append(out, c)
		}
	}
	for _, c := range extra {
		if strings.Contains(normalize(c.Name), q) ||
			strings.Contains(normalize(c.ASCII), q) ||
			strings.Contains(normalize(c.Country), q) ||
			strings.Contains(normalize(c.Region), q) {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Pop > out[j].Pop })
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}
