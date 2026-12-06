package compromise

import (
	"regexp"
	"strings"
	"unicode"
)

// Port of compromise/src/3-three/verbs (find.js, api/parse/root.js,
// api/parse/index.js, api/toJSON.js, api/lib.js) and
// src/2-two/preTagger/methods/transform/verbs/toInfinitive + suffix-thumb.

// VerbMatch is one verb phrase found by Doc.Verbs(), matching
// doc.verbs().json({ offset: true, text: true, terms: { offset: true, text: true } }).
type VerbMatch struct {
	Span
	Root       string
	Infinitive string
}

// Verbs finds verb phrases and resolves each phrase's infinitive form.
func (d *Doc) Verbs() []VerbMatch {
	return d.All().Verbs()
}

// VerbsView returns the View of verb phrases (doc.verbs()).
func (v *View) VerbsView() *View {
	m := v.Match("<Verb>")
	m = m.NotPattern("#Conjunction")
	m = m.NotPattern("#Preposition")
	m = m.SplitAfter("@hasComma")
	m = m.SplitAfter("[(do|did|am|was|is|will)] (is|was)", "0")
	m = m.SplitBefore("(#Verb && !#Copula) [being] #Verb", "0")
	m = m.SplitBefore("#Verb [to be] #Verb", "0")
	m = m.SplitAfter("[help] #PresentTense", "0")
	m = m.SplitBefore("(#PresentTense|#PastTense) [#Copula]$", "0")
	m = m.SplitBefore("(#PresentTense|#PastTense) [will be]$", "0")
	m = m.SplitBefore("(#PresentTense|#PastTense) [(had|has)]", "0")
	m = m.NotPattern("#Reflexive$")
	m = m.NotPattern("#Adjective")
	m = m.SplitAfter("[#PastTense] #PastTense", "0")
	m = m.SplitAfter("[#PastTense] #Auxiliary+ #PastTense", "0")
	m = m.SplitAfter("#Copula [#Gerund] #PastTense", "0")
	m = m.If("#Verb")
	if m.Has("(#Verb && !#Auxiliary) #Adverb+? #Copula") {
		m = m.SplitBefore("#Copula")
	}
	return m
}

// Verbs finds verb phrases in the view and computes each phrase's root and infinitive.
func (v *View) Verbs() []VerbMatch {
	mv := v.VerbsView()
	spans := mv.Spans()
	each := mv.Each()
	out := make([]VerbMatch, 0, len(each))
	for i, sub := range each {
		if i >= len(spans) {
			break
		}
		root, inf := verbRootAndInfinitive(sub)
		out = append(out, VerbMatch{
			Span:       spans[i],
			Root:       root,
			Infinitive: inf,
		})
	}
	return out
}

// verbRootAndInfinitive ports parseVerb + toJSON's root/infinitive computation.
func verbRootAndInfinitive(view *View) (rootText, infinitive string) {
	vb := view.Detached()
	vb.expandContractions()
	root := getMainVerb(vb)
	rootText = root.textForm("text")
	str := root.textForm("normal")
	infinitive = toInfinitive(str, vb.doc.m, getVerbTense(root))
	return rootText, infinitive
}

// getMainVerb ports src/3-three/verbs/api/parse/root.js.
func getMainVerb(vb *View) *View {
	root := vb
	if vb.WordCount() > 1 {
		root = vb.NotPattern("(#Negative|#Auxiliary|#Modal|#Adverb|#Prefix)")
	}
	if root.Len() > 1 && !root.Has("#Phrasal #Particle") {
		root = root.Last()
	}
	root = root.NotPattern("(want|wants|wanted) to")
	if !root.Found() {
		root = vb.NotPattern("#Negative")
		return root
	}
	return root
}

// getVerbTense ports src/3-three/verbs/api/lib.js getTense.
func getVerbTense(m *View) string {
	switch {
	case m.Has("#Infinitive"):
		return "Infinitive"
	case m.Has("#Participle"):
		return "Participle"
	case m.Has("#PastTense"):
		return "PastTense"
	case m.Has("#Gerund"):
		return "Gerund"
	case m.Has("#PresentTense"):
		return "PresentTense"
	default:
		return ""
	}
}

var (
	reTitleCaseStart   = regexp.MustCompile(`^\p{Lu}[\p{Ll}'’]`)
	reLeadAsciiOrLatin = regexp.MustCompile(`^ *[a-z\x{00C0}-\x{00FF}]`)
)

func toTitleCaseJS(s string) string {
	return reLeadAsciiOrLatin.ReplaceAllStringFunc(s, func(m string) string {
		rs := []rune(m)
		rs[len(rs)-1] = unicode.ToUpper(rs[len(rs)-1])
		return string(rs)
	})
}

// expandContractions ports view.contractions().expand() on a detached view.
func (v *View) expandContractions() {
	m := v.Match("@hasContraction+")
	docs, _ := m.docs()
	for _, terms := range docs {
		if len(terms) == 0 {
			continue
		}
		isTC := reTitleCaseStart.MatchString(terms[0].Text)
		for i, t := range terms {
			t.Text = t.Implicit
			t.Implicit = ""
			if i < len(terms)-1 && t.Post == "" {
				t.Post += " "
			}
		}
		if isTC {
			terms[0].Text = toTitleCaseJS(terms[0].Text)
		}
	}
	if len(docs) > 0 {
		for _, terms := range v.doc.document {
			for _, t := range terms {
				normalizeTerm(t, v.doc.m)
			}
		}
	}
}

// --- verb toInfinitive + suffix-thumb ---------------------------------------

var copulaInfMap = map[string]string{
	"are":   "be",
	"were":  "be",
	"been":  "be",
	"is":    "be",
	"am":    "be",
	"was":   "be",
	"be":    "be",
	"being": "be",
}

var guessVerbTenseMap = map[string]string{
	// Gerund
	"ing": "Gerund",
	// Actor
	"erer": "Actor",
	// Infinitive
	"ate": "Infinitive", "ize": "Infinitive", "tion": "Infinitive", "rify": "Infinitive",
	"then": "Infinitive", "ress": "Infinitive", "ify": "Infinitive", "age": "Infinitive",
	"nce": "Infinitive", "ect": "Infinitive", "ise": "Infinitive", "ine": "Infinitive",
	"ish": "Infinitive", "ace": "Infinitive", "ash": "Infinitive", "ure": "Infinitive",
	"tch": "Infinitive", "end": "Infinitive", "ack": "Infinitive", "and": "Infinitive",
	"ute": "Infinitive", "ade": "Infinitive", "ock": "Infinitive", "ite": "Infinitive",
	"ase": "Infinitive", "ose": "Infinitive", "use": "Infinitive", "ive": "Infinitive",
	"int": "Infinitive", "nge": "Infinitive", "lay": "Infinitive", "est": "Infinitive",
	"ain": "Infinitive", "ant": "Infinitive", "ent": "Infinitive", "eed": "Infinitive",
	"er": "Infinitive", "le": "Infinitive", "unk": "Infinitive", "ung": "Infinitive",
	"upt": "Infinitive", "en": "Infinitive",
	// PastTense
	"ept": "PastTense", "ed": "PastTense", "lt": "PastTense", "nt": "PastTense",
	"ew": "PastTense", "ld": "PastTense",
	// PresentTense
	"rks": "PresentTense", "cks": "PresentTense", "nks": "PresentTense", "ngs": "PresentTense",
	"mps": "PresentTense", "tes": "PresentTense", "zes": "PresentTense", "ers": "PresentTense",
	"les": "PresentTense", "acks": "PresentTense", "ends": "PresentTense", "ands": "PresentTense",
	"ocks": "PresentTense", "lays": "PresentTense", "eads": "PresentTense", "lls": "PresentTense",
	"els": "PresentTense", "ils": "PresentTense", "ows": "PresentTense", "nds": "PresentTense",
	"ays": "PresentTense", "ams": "PresentTense", "ars": "PresentTense", "ops": "PresentTense",
	"ffs": "PresentTense", "als": "PresentTense", "urs": "PresentTense", "lds": "PresentTense",
	"ews": "PresentTense", "ips": "PresentTense", "es": "PresentTense", "ts": "PresentTense",
	"ns": "PresentTense",
	// Participle
	"ken": "Participle", "wn": "Participle",
}

func guessTense(str string) string {
	rs := []rune(str)
	n := len(rs)
	if n >= 3 {
		if t, ok := guessVerbTenseMap[string(rs[n-3:])]; ok {
			return t
		}
	}
	if n >= 2 {
		if t, ok := guessVerbTenseMap[string(rs[n-2:])]; ok {
			return t
		}
	}
	if n >= 1 && rs[n-1] == 's' {
		return "PresentTense"
	}
	return ""
}

func suffixConvert(str string, sm *suffixModel) string {
	if sm == nil {
		return str
	}
	// 01: full-word exceptions
	if v, ok := sm.Ex[str]; ok && v != "" {
		return v
	}
	// 02: suffixes that pass word through
	for _, s := range sm.Same {
		if strings.HasSuffix(str, s) {
			return str
		}
	}
	// 03: suffix rules, longest first (UTF-16 / rune indices; English words are BMP)
	rs := []rune(str)
	for i := len(rs) - 1; i >= 1; i-- {
		size := len(rs) - i
		suff := string(rs[size:])
		if repl, ok := sm.Fwd[suff]; ok {
			out := string(rs[:size]) + repl
			if out != "" {
				return out
			}
		}
		if repl, ok := sm.Both[suff]; ok {
			out := string(rs[:size]) + repl
			if out != "" {
				return out
			}
		}
	}
	if repl, ok := sm.Fwd[""]; ok {
		if out := str + repl; out != "" {
			return out
		}
	}
	if repl, ok := sm.Both[""]; ok {
		if out := str + repl; out != "" {
			return out
		}
	}
	return str
}

func toInfinitive(str string, m *model, tense string) string {
	parts := strings.Split(str, " ")
	prefix, verb, particle := "", parts[0], ""
	if len(parts) > 1 {
		particle = parts[1]
	}
	if particle != "" && m.prefixes[verb] {
		prefix = verb
		verb = particle
		particle = ""
	}
	if tense == "" {
		tense = guessTense(str)
	}
	var inf string
	if c, ok := copulaInfMap[str]; ok {
		inf = c
	} else {
		switch tense {
		case "Participle":
			inf = suffixConvert(verb, &m.verbModels.FromParticiple)
		case "PastTense":
			inf = suffixConvert(verb, &m.verbModels.FromPast)
		case "PresentTense":
			inf = suffixConvert(verb, &m.verbModels.FromPresent)
		case "Gerund":
			inf = suffixConvert(verb, &m.verbModels.FromGerund)
		default:
			return str
		}
	}
	if particle != "" {
		inf += " " + particle
	}
	if prefix != "" {
		inf = prefix + " " + inf
	}
	return inf
}
