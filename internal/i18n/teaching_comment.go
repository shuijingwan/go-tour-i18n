package i18n

import "sort"

// SafeTeachingCommentSpans reuses Tour's conservative Go-fragment analyzer.
// Unknown fragments remain entirely protected, including block comments.
type TeachingSpan struct{ Start, End int }

// SafeTeachingCommentBodies exposes complete comment coordinates and their
// source-bound identifiers. A Page keeps one linguistic slot per comment so
// atomic identifiers can follow the target language's word order.
type TeachingCommentBody struct {
	TeachingSpan
	Identifiers     []TeachingSpan
	CodeIdentifiers []string
}

func SafeTeachingCommentBodies(code string) []TeachingCommentBody {
	a := analyzePreformattedGo(code)
	if a.Static {
		return nil
	}
	ids := []string{}
	for id := range a.CodeIdentifiers {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := []TeachingCommentBody{}
	for _, c := range a.Comments {
		if !c.Translatable {
			continue
		}
		body := TeachingCommentBody{TeachingSpan: TeachingSpan{c.BodyStart, c.BodyEnd}, CodeIdentifiers: ids}
		for _, id := range c.Identifiers {
			body.Identifiers = append(body.Identifiers, TeachingSpan{id.Start, id.End})
		}
		out = append(out, body)
	}
	return out
}

func SafeTeachingCommentSpans(code string) []TeachingSpan {
	out := []TeachingSpan{}
	for _, c := range SafeTeachingCommentBodies(code) {
		pos := c.Start
		for _, i := range c.Identifiers {
			if pos < i.Start {
				out = append(out, TeachingSpan{pos, i.Start})
			}
			pos = i.End
		}
		if pos < c.End {
			out = append(out, TeachingSpan{pos, c.End})
		}
	}
	return out
}
