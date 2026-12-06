// Copyright (c) 2026 Maximilian Gaedig
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package bridgev2

import (
	"encoding/json"
	"errors"
	"testing"

	"maunium.net/go/mautrix/event"
)

// galleryEventJSON is the shape Element X (matrix-rust-sdk/ruma) sends for MSC4274.
const galleryEventJSON = `{
	"msgtype": "dm.filament.gallery",
	"body": "two photos",
	"itemtypes": [
		{"itemtype": "m.image", "body": "a.jpg", "filename": "a.jpg", "url": "mxc://example.com/a", "info": {"mimetype": "image/jpeg", "size": 1000}},
		{"itemtype": "m.video", "body": "b.mp4", "filename": "b.mp4", "url": "mxc://example.com/b", "info": {"mimetype": "video/mp4", "size": 2000}}
	]
}`

func parseGallery(t *testing.T, raw string) *event.MessageEventContent {
	t.Helper()
	var content event.MessageEventContent
	if err := json.Unmarshal([]byte(raw), &content); err != nil {
		t.Fatal(err)
	}
	return &content
}

func galleryCaps(withGallery bool) *event.RoomFeatures {
	caps := &event.RoomFeatures{File: event.FileFeatureMap{
		event.MsgImage: {MimeTypes: map[string]event.CapabilitySupportLevel{"image/*": event.CapLevelFullySupported}, Caption: event.CapLevelFullySupported},
		event.MsgVideo: {MimeTypes: map[string]event.CapabilitySupportLevel{"video/*": event.CapLevelFullySupported}, Caption: event.CapLevelFullySupported},
	}}
	if withGallery {
		caps.File[event.MsgUnstableGallery] = &event.FileFeatures{Caption: event.CapLevelFullySupported}
	}
	return caps
}

func TestGetGalleryItemsSetsMsgType(t *testing.T) {
	items := parseGallery(t, galleryEventJSON).GetGalleryItems()
	if len(items) != 2 || items[0].MsgType != event.MsgImage || items[1].MsgType != event.MsgVideo {
		t.Fatalf("unexpected items: %+v", items)
	}
	if items[0].URL != "mxc://example.com/a" {
		t.Fatalf("item URL lost: %q", items[0].URL)
	}
}

func TestCheckGalleryCaps(t *testing.T) {
	portal := &Portal{}
	if err := portal.checkMessageContentCaps(galleryCaps(true), parseGallery(t, galleryEventJSON)); err != nil {
		t.Fatalf("gallery rejected by a connector that declares it: %v", err)
	}
	if err := portal.checkMessageContentCaps(galleryCaps(false), parseGallery(t, galleryEventJSON)); !errors.Is(err, ErrUnsupportedMessageType) {
		t.Fatalf("gallery accepted by a connector that doesn't declare it: %v", err)
	}
	pdf := parseGallery(t, `{"msgtype":"dm.filament.gallery","body":"","itemtypes":[{"itemtype":"m.file","body":"x.pdf","url":"mxc://example.com/x"}]}`)
	if err := portal.checkMessageContentCaps(galleryCaps(true), pdf); !errors.Is(err, ErrUnsupportedMessageType) {
		t.Fatalf("item of an undeclared type accepted: %v", err)
	}
	badMime := parseGallery(t, `{"msgtype":"dm.filament.gallery","body":"","itemtypes":[{"itemtype":"m.image","body":"x","url":"mxc://example.com/x","info":{"mimetype":"application/zip"}}]}`)
	if err := portal.checkMessageContentCaps(galleryCaps(true), badMime); !errors.Is(err, ErrUnsupportedMediaType) {
		t.Fatalf("item with an unsupported mime type accepted: %v", err)
	}
	empty := parseGallery(t, `{"msgtype":"dm.filament.gallery","body":"","itemtypes":[]}`)
	if err := portal.checkMessageContentCaps(galleryCaps(true), empty); !errors.Is(err, ErrUnsupportedMessageType) {
		t.Fatalf("empty gallery accepted: %v", err)
	}
}
