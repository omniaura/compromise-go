// Dumps the compiled compromise model that the Go port embeds.
//
// The Go package ports compromise's algorithms; the data (lexicon, tag set,
// suffix/regex tables, switch clues and the post-tagger rules, already parsed
// by compromise's own match-syntax parser) comes straight from the JS world so
// the two cannot drift apart silently. Re-run after bumping compromise:
//
//   cd tools/dump-model && npm ci && node dump.mjs > ../../model/model.json
import nlp from 'compromise'
import { readFileSync } from 'node:fs'


const version = JSON.parse(readFileSync(new URL('./node_modules/compromise/package.json', import.meta.url))).version

const world = nlp.world()
const { model, methods } = world

const re = r => ({ source: r.source, flags: r.flags })

// regex tables are [RegExp, tag, reason?]
const regTable = arr => arr.map(([r, tag, reason]) => ({ ...re(r), tag, reason: reason || '' }))

const tagSet = {}
for (const [k, v] of Object.entries(model.one.tagSet)) {
  tagSet[k] = { not: v.not || [], parents: v.parents || [], children: v.children || [] }
}

const endsWith = {}
for (const [ch, arr] of Object.entries(model.two.endsWith)) {
  endsWith[ch] = regTable(arr)
}

// one parsed match token; Sets and RegExps become plain JSON
const reg = r => {
  const out = {}
  for (const [k, v] of Object.entries(r)) {
    if (v === undefined) continue
    if (k === 'choices') out.choices = v.map(block => block.map(reg))
    else if (k === 'fastOr') out.fastOr = Array.from(v)
    else if (k === 'regex') out.regex = re(v)
    else out[k] = v
  }
  return out
}

const buildNetOut = (ruleList) => {
  const ms = ruleList.map(m => ({ ...m }))
  const built = methods.one.buildNet(ms, world)
  const idx = new Map(ms.map((m, i) => [m, i]))
  return {
    matches: ms.map(m => {
      const o = {}
      for (const [k, v] of Object.entries(m)) {
        if (v === undefined) continue
        if (k === 'regs' || k === 'notIf') o[k] = v.map(reg)
        else o[k] = v
      }
      return o
    }),
    // Object.keys order is significant: getHooks() concatenates in this order.
    hooks: Object.keys(built.hooks).map(k => [k, built.hooks[k].map(m => idx.get(m))]),
    always: built.always.map(m => idx.get(m)),
  }
}

// The post-tagger net, built exactly as postTagger() builds it.
const netOut = buildNetOut(model.two.matches)

// Chunker matcher rules from compromise/src/3-three/chunker/compute/03-matcher.js.
const chunkerRules = [
  { match: '[that] #Determiner #Noun', group: 0, chunk: 'Pivot' },
  { match: '#PastTense [that]', group: 0, chunk: 'Pivot' },
  { match: '[so] #Determiner', group: 0, chunk: 'Pivot' },
  { match: '#Copula #Adverb+? [#Adjective]', group: 0, chunk: 'Adjective' },
  { match: '#Adjective and #Adjective', chunk: 'Adjective' },
  { match: '#Adverb+ and #Adverb #Verb', chunk: 'Verb' },
  { match: '#Gerund #Adjective$', chunk: 'Verb' },
  { match: '#Gerund to #Verb', chunk: 'Verb' },
  { match: '#PresentTense and #PresentTense', chunk: 'Verb' },
  { match: '#Adverb #Negative', chunk: 'Verb' },
  { match: '(want|wants|wanted) to #Infinitive', chunk: 'Verb' },
  { match: '#Verb #Reflexive', chunk: 'Verb' },
  { match: '#Verb [to] #Adverb? #Infinitive', group: 0, chunk: 'Verb' },
  { match: '[#Preposition] #Gerund', group: 0, chunk: 'Verb' },
  { match: '#Infinitive [that] <Noun>', group: 0, chunk: 'Verb' },
  { match: '#Noun of #Determiner? #Noun', chunk: 'Noun' },
  { match: '#Value+ #Adverb? #Adjective', chunk: 'Noun' },
  { match: 'the [#Adjective] #Noun', chunk: 'Noun' },
  { match: '#Singular in #Determiner? #Singular', chunk: 'Noun' },
  { match: '#Plural [in] #Determiner? #Noun', group: 0, chunk: 'Pivot' },
  { match: '#Noun and #Determiner? #Noun', notIf: '(#Possessive|#Pronoun)', chunk: 'Noun' },
]
const chunkerNetOut = buildNetOut(chunkerRules)

const suffixModel = (m) => ({
  ex: m.ex || {},
  same: m.same || [],
  fwd: m.fwd || {},
  both: m.both || {},
})
const verbModels = {
  fromPast: suffixModel(model.two.models.fromPast),
  fromPresent: suffixModel(model.two.models.fromPresent),
  fromGerund: suffixModel(model.two.models.fromGerund),
  fromParticiple: suffixModel(model.two.models.fromParticiple),
}

const keys = obj => Object.keys(obj)

const out = {
  version,
  one: {
    tagSet,
    contractions: model.one.contractions,
    numberSuffixes: keys(model.one.numberSuffixes),
    aliases: model.one.aliases,
    abbreviations: keys(model.one.abbreviations),
    prefixes: keys(model.one.prefixes),
    suffixes: keys(model.one.suffixes),
    prePunctuation: keys(model.one.prePunctuation),
    postPunctuation: keys(model.one.postPunctuation),
    lexicon: model.one.lexicon,
    unicode: model.one.unicode,
    emoticons: keys(model.one.emoticons),
    multiCache: model.one._multiCache,
    frozenLex: model.one.frozenLex,
  },
  two: {
    switches: model.two.switches,
    clues: model.two.clues,
    neighbours: model.two.neighbours,
    regexNormal: regTable(model.two.regexNormal),
    regexText: regTable(model.two.regexText),
    regexNumbers: regTable(model.two.regexNumbers),
    endsWith,
    // index i holds the patterns of length i (index 0/1 are empty objects)
    suffixPatterns: model.two.suffixPatterns,
    prefixPatterns: model.two.prefixPatterns,
    orgWords: keys(model.two.orgWords),
    placeWords: keys(model.two.placeWords),
    verbModels,
  },
  net: netOut,
  chunkerNet: chunkerNetOut,
}

process.stdout.write(JSON.stringify(out))
