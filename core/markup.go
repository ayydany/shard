package core

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// The small part of Obsidian Markdown that inbox tasks use.
var (
	token = regexp.MustCompile(
		"`(?P<code>[^`]+)`" +
			`|\[\[(?P<wiki>[^\]|]+)(?:\|(?P<alias>[^\]]+))?\]\]` +
			`|\[(?P<label>[^\]]+)\]\((?P<href>[^)` + spaces + `]+)\)` +
			`|\*\*(?P<bold>.+?)\*\*` +
			`|(?P<url>https?://[^` + spaces + `<>)\]]+)` +
			`|#(?P<tag>[A-Za-z][` + word + `/-]*)`)
	safeLink = regexp.MustCompile(`^(?i:https?|obsidian)://`)
	escaper  = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#x27;")
)

// Link is something to open.
type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Rendered is a line of Markdown in every form that the views need.
type Rendered struct {
	Plain string   `json:"plain"`
	HTML  string   `json:"html"`
	Links []Link   `json:"links"`
	Tags  []string `json:"tags"`
}

func render(text, vault string) Rendered {
	var plain, html strings.Builder
	out := Rendered{Links: []Link{}, Tags: []string{}}
	write := func(text string) {
		plain.WriteString(text)
		html.WriteString(escaper.Replace(text))
	}
	wrap := func(tag, text string) {
		html.WriteString("<" + tag + ">")
		write(text)
		html.WriteString("</" + tag + ">")
	}
	link := func(label, url string) {
		if !safeLink.MatchString(url) {
			write(label)
			return
		}
		html.WriteString(`<a href="` + escaper.Replace(url) + `">`)
		write(label)
		html.WriteString("</a>")
		out.Links = append(out.Links, Link{label, url})
	}

	written, from := 0, 0
	for {
		found := token.FindStringSubmatchIndex(text[from:])
		if found == nil {
			break
		}
		group := func(name string) string {
			i := 2 * token.SubexpIndex(name)
			if found[i] < 0 {
				return ""
			}
			return text[from+found[i] : from+found[i+1]]
		}
		start, end := from+found[0], from+found[1]
		if tag := group("tag"); tag != "" {
			// A # in the middle of a word is not a tag.
			if before, _ := utf8.DecodeLastRuneInString(text[:start]); start > 0 && !isSpace(before) {
				from = start + 1
				continue
			}
			write(text[written:start])
			out.Tags = append(out.Tags, tag)
		} else {
			write(text[written:start])
			switch {
			case group("code") != "":
				wrap("code", group("code"))
			case group("wiki") != "":
				target := group("wiki")
				label := group("alias")
				if label == "" {
					label = target[strings.LastIndex(target, "/")+1:]
				}
				link(label, noteURL(vault, target))
			case group("label") != "":
				link(group("label"), group("href"))
			case group("bold") != "":
				wrap("b", group("bold"))
			default:
				link(group("url"), group("url"))
			}
		}
		written, from = end, end
	}
	write(text[written:])
	out.Plain, out.HTML = oneLine(plain.String()), oneLine(html.String())
	return out
}
