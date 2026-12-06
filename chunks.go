package compromise

// Port of compromise/src/3-three/chunker/compute (01-easy, 02-neighbours,
// 03-matcher, 04-fallback, 05-fixUp).

func (m *model) chunks(document [][]*Term) {
	// 01-easy.js
	for _, terms := range document {
		for _, t := range terms {
			switch t.Normal {
			case "this":
				t.Chunk = "Noun"
				continue
			case "then":
				t.Chunk = "Pivot"
				continue
			}
			if t.Tags.Has("Verb") {
				t.Chunk = "Verb"
				continue
			}
			if t.Tags.Has("Noun") || t.Tags.Has("Determiner") {
				t.Chunk = "Noun"
				continue
			}
			if t.Tags.Has("Value") {
				t.Chunk = "Noun"
				continue
			}
			if t.Tags.Has("QuestionWord") {
				t.Chunk = "Pivot"
				continue
			}
		}
	}

	// 02-neighbours.js
	for _, terms := range document {
		for i, t := range terms {
			if t.Chunk != "" {
				continue
			}
			var onLeft, onRight *Term
			if i > 0 {
				onLeft = terms[i-1]
			}
			if i+1 < len(terms) {
				onRight = terms[i+1]
			}
			if t.Tags.Has("Adjective") {
				if onLeft != nil && onLeft.Tags.Has("Copula") {
					t.Chunk = "Adjective"
					continue
				}
				if onLeft != nil && onLeft.Tags.Has("Determiner") {
					t.Chunk = "Noun"
					continue
				}
				if onRight != nil && onRight.Tags.Has("Noun") {
					t.Chunk = "Noun"
					continue
				}
				continue
			}
			if t.Tags.Has("Adverb") || t.Tags.Has("Negative") {
				if onLeft != nil && onLeft.Tags.Has("Adjective") {
					t.Chunk = "Adjective"
					continue
				}
				if onLeft != nil && onLeft.Tags.Has("Verb") {
					t.Chunk = "Verb"
					continue
				}
				if onRight != nil && onRight.Tags.Has("Adjective") {
					t.Chunk = "Adjective"
					continue
				}
				if onRight != nil && onRight.Tags.Has("Verb") {
					t.Chunk = "Verb"
					continue
				}
			}
		}
	}

	// 03-matcher.js: view.sweep(net) over full document
	if m.chunkerNet != nil {
		hits := m.chunkerNet.bulkMatch(document)
		m.bulkTagger(hits, document)
	}

	// 04-fallback.js
	for _, terms := range document {
		for _, t := range terms {
			if t.Chunk == "" {
				switch {
				case t.Tags.Has("Conjunction"):
					t.Chunk = "Pivot"
				case t.Tags.Has("Preposition"):
					t.Chunk = "Pivot"
				case t.Tags.Has("Adverb"):
					t.Chunk = "Verb"
				default:
					t.Chunk = "Noun"
				}
			}
		}
	}

	// 05-fixUp.js
	type chunkRun struct {
		chunk string
		terms []*Term
	}
	var byChunk []chunkRun
	current := ""
	for _, terms := range document {
		for _, t := range terms {
			if current != "" && t.Chunk == current {
				byChunk[len(byChunk)-1].terms = append(byChunk[len(byChunk)-1].terms, t)
			} else {
				byChunk = append(byChunk, chunkRun{chunk: t.Chunk, terms: []*Term{t}})
				current = t.Chunk
			}
		}
	}
	for _, c := range byChunk {
		if c.chunk == "Verb" {
			hasVerb := false
			for _, t := range c.terms {
				if t.Tags.Has("Verb") {
					hasVerb = true
					break
				}
			}
			if !hasVerb {
				for _, t := range c.terms {
					t.Chunk = ""
				}
			}
		}
	}
}
