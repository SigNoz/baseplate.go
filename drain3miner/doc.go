// Package drain3miner groups lines of text, such as log messages, span
// names or SQL statements, into patterns: templates such as
// "user <*> logged in from <*>", where <*> stands for the tokens that vary
// between the lines of a pattern.
//
// # Modes
//
// [Config.Mode] picks the algorithm. [ModeStream] is the only mode: it
// mines lines one at a time with Drain (He et al., ICWS 2017), following
// Drain3 0.9.11, so each line has its pattern as soon as it is processed.
//
// # Usage
//
// [New] returns a [Miner]. [Miner.Process] puts a line into a pattern and
// returns it, [Miner.Match] finds a line's pattern without changing any,
// and [Miner.Patterns] lists the patterns so far:
//
//	miner, err := drain3miner.New(drain3miner.DefaultConfig())
//	if err != nil {
//		return err
//	}
//
//	for _, line := range lines {
//		pattern, change := miner.Process(line)
//		// Store pattern.ID with the line; record change when not nil.
//	}
//
//	for _, pattern := range miner.Patterns() {
//		// Use pattern.Template and pattern.Count.
//	}
//
// [Miner.ProcessBatch] does the same for many lines at once, such as the
// bodies of one request's logs, and returns the same patterns and changes
// as calling Process for each line in order.
//
// # Patterns
//
// A line is split into tokens on whitespace and on
// [DrainConfig.ExtraDelimiters]. Lines with different token counts never
// share a pattern. A line joins the pattern with the most equal tokens at
// the same positions, once at least [DrainConfig.SimThreshold] of the
// tokens are equal; the tokens that differ become
// [DrainConfig.ParamString]. A template never becomes more specific, and
// tokens with a digit are treated as values unless
// [DrainConfig.KeepNumericTokens] is set.
//
// A pattern's ID is the 64-bit FNV-1a hash of its template, so miners that
// reach the same template agree on its ID, across processes and restarts.
// When a template widens, its ID changes: [Miner.Process] returns a
// [Change] from the old ID to the new one, and a Change from 0 when it
// creates a pattern. Two patterns can share a template, and then
// an ID. With [DrainConfig.MaxClusters] set, the least recently used
// pattern is dropped when a new one would exceed it; a later line like it
// creates a new pattern.
//
// With [DrainConfig.MaxLineLength] set, only that many bytes of a line,
// cut back to a whole character, are split into tokens, which bounds what
// a pattern keeps; the template then ends where the line was cut.
//
// Lines are not masked: a caller that wants values such as IDs or
// timestamps replaced does so before processing the line.
//
// # State
//
// [Miner.State] saves what a miner learned, its patterns and how it routes
// lines to them, and [Miner.LoadState] restores it into another miner, for
// example after a restart. The state holds no settings: the loading miner
// keeps its own, and rejects state saved with another
// [DrainConfig.Depth] or [DrainConfig.ParamString]. A loading miner with
// a lower [DrainConfig.MaxClusters] drops the least recently used patterns
// beyond it. A miner without MaxClusters doesn't track use, so state it
// saves is in creation order and the earliest created patterns go first.
//
// # Concurrency
//
// A [Miner] is safe for concurrent use. Lines with different token counts
// never share a pattern, so the miner keeps each token count's patterns
// apart, each behind its own lock. [Miner.Process] calls for lines that
// fit a pattern as it is run together, as do [Miner.ProcessBatch] calls
// whose lines all fit, [Miner.Match], [Miner.Patterns] and [Miner.State].
// Creating a pattern or widening a template locks only the patterns of
// that line's token count, so lines of other token counts go on; a batch
// with such a line processes all its lines under the locks of their token
// counts. [Miner.LoadState] swaps in the loaded patterns at once.
//
// # Errors
//
// [New] returns a [github.com/SigNoz/baseplate.go/errors.TypeInvalidInput]
// error with [CodeModeInvalid] for an unknown mode and [CodeConfigInvalid]
// for a Drain setting out of range, [NewMode] one with [CodeModeInvalid],
// and [Miner.LoadState] one with [CodeStateInvalid].
package drain3miner
