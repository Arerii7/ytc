package main

import (
	"bufio"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	"github.com/Arerii7/ytc/internal/core"
	"github.com/Arerii7/ytc/internal/models"
	"github.com/Arerii7/ytc/internal/storage"
)

type channelRef struct{ ref, name string }

func parseSubscriptions(r io.Reader) ([]channelRef, error) {
	in := bufio.NewReader(r)
	if prefix, _ := in.Peek(3); string(prefix) == "\ufeff" {
		in.Discard(3)
	}
	for {
		b, err := in.ReadByte()
		if err != nil {
			return nil, fmt.Errorf("empty subscription file: %w", err)
		}
		if !strings.ContainsRune(" \r\n\t", rune(b)) {
			in.UnreadByte()
			if b == '<' {
				return parseOPML(in)
			}
			break
		}
	}

	// Takeout localizes its header but preserves ID, URL, title order.
	reader := csv.NewReader(in)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	var refs []channelRef
	for row := 0; ; row++ {
		fields, err := reader.Read()
		if err == io.EOF {
			return refs, nil
		}
		if err != nil {
			return nil, err
		}
		if len(fields) < 3 {
			if row == 0 {
				return nil, fmt.Errorf("expected Takeout CSV with three columns")
			}
			refs = append(refs, channelRef{})
			continue
		}
		id := strings.TrimSpace(fields[0])
		if row == 0 && !strings.HasPrefix(id, "UC") && !strings.Contains(fields[1], "youtube.com/") {
			continue
		}
		if len(id) != 24 || !strings.HasPrefix(id, "UC") {
			id = fields[1]
		}
		refs = append(refs, channelRef{id, fields[2]})
	}
}

func parseOPML(r io.Reader) ([]channelRef, error) {
	decoder := xml.NewDecoder(r)
	var refs []channelRef
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return refs, nil
		}
		if err != nil {
			return nil, err
		}
		element, ok := token.(xml.StartElement)
		if !ok || !strings.EqualFold(element.Name.Local, "outline") {
			continue
		}
		var feed, link, title, text string
		for _, attr := range element.Attr {
			switch strings.ToLower(attr.Name.Local) {
			case "xmlurl":
				feed = attr.Value
			case "htmlurl", "url":
				link = attr.Value
			case "title":
				title = attr.Value
			case "text":
				text = attr.Value
			}
		}
		if feed == "" {
			feed = link
		}
		if title == "" {
			title = text
		}
		if feed != "" {
			refs = append(refs, channelRef{feed, title})
		}
	}
}

func manageSubscriptions(store *storage.Store, path, channel, proxy string) error {
	if path != "" && channel != "" {
		return fmt.Errorf("choose either --import or --subscribe")
	}
	label := strings.TrimSpace(channel)
	if _, handle, ok := strings.Cut(label, "/@"); ok {
		if end := strings.IndexAny(handle, "/?#"); end >= 0 {
			handle = handle[:end]
		}
		label = "@" + handle
	} else if !strings.HasPrefix(label, "@") {
		label = ""
	}
	refs := []channelRef{{channel, label}}
	if path != "" {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		refs, err = parseSubscriptions(f)
		if err != nil {
			return err
		}
	}
	var subs []models.Subscription
	for _, item := range refs {
		id, err := core.ResolveChannel(item.ref, proxy)
		if err != nil {
			if path == "" {
				return err
			}
			continue
		}
		name := strings.TrimSpace(strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return ' '
			}
			return r
		}, item.name))
		if name == "" {
			name = id
		}
		subs = append(subs, models.Subscription{ChannelID: id, ChannelName: name})
	}
	if len(subs) == 0 {
		return fmt.Errorf("no valid YouTube subscriptions found (%d entries)", len(refs))
	}
	added, err := store.ImportSubscriptions(subs)
	if err != nil {
		return err
	}
	if path == "" {
		if added == 0 {
			fmt.Printf("Already subscribed to %s\n", subs[0].ChannelID)
		} else {
			fmt.Printf("Subscribed to %s\n", subs[0].ChannelID)
		}
	} else {
		fmt.Printf("Added %d, duplicates %d, skipped %d\n", added, len(subs)-added, len(refs)-len(subs))
	}
	return nil
}
