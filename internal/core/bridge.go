package core

/*
#cgo CFLAGS: -I${SRCDIR}/../../rust/ytcore
#cgo linux LDFLAGS: ${SRCDIR}/../../rust/ytcore/target/release/libytcore.a -lm -ldl -lpthread
#cgo darwin LDFLAGS: ${SRCDIR}/../../rust/ytcore/target/release/libytcore.a -framework Security -framework CoreFoundation -lm
#include <stdlib.h>
#include "ytcore.h"
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unsafe"

	"github.com/Arerii7/ytc/internal/models"
)

// Inputs are borrowed by Rust for the duration of a call. Embedded NUL
// would silently truncate a value before CStr::from_ptr can validate it.
func checkStrings(values ...string) error {
	for _, v := range values {
		if strings.ContainsRune(v, 0) {
			return errors.New("ytcore input contains NUL")
		}
	}
	return nil
}

type ffiEnvelope[T any] struct {
	OK    bool   `json:"ok"`
	Data  T      `json:"data"`
	Error string `json:"error"`
}

func decodeEnvelope[T any](ptr *C.char) (T, error) {
	var zero T
	if ptr == nil {
		return zero, errors.New("ytcore returned null pointer")
	}
	defer C.ytcore_free_string(ptr)

	raw := C.GoString(ptr)
	var env ffiEnvelope[T]
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		return zero, fmt.Errorf("ytcore response decode error: %w", err)
	}
	if !env.OK {
		if env.Error == "" {
			return zero, errors.New("ytcore unknown error")
		}
		return zero, errors.New(env.Error)
	}
	return env.Data, nil
}

func Search(query, filter string, limit int, hideShorts bool, proxy string) ([]models.VideoItem, error) {
	if err := checkStrings(query, filter, proxy); err != nil {
		return nil, err
	}
	cq := C.CString(query)
	defer C.free(unsafe.Pointer(cq))
	cf := C.CString(filter)
	defer C.free(unsafe.Pointer(cf))
	cp := C.CString(proxy)
	defer C.free(unsafe.Pointer(cp))

	var hs C.int32_t
	if hideShorts {
		hs = 1
	}

	res := C.ytcore_search(cq, cf, C.int32_t(limit), hs, cp)
	return decodeEnvelope[[]models.VideoItem](res)
}

func SearchPage(query, filter, continuation string, hideShorts bool, proxy string) (models.SearchPage, error) {
	if err := checkStrings(query, filter, continuation, proxy); err != nil {
		return models.SearchPage{}, err
	}
	cq := C.CString(query)
	defer C.free(unsafe.Pointer(cq))
	cf := C.CString(filter)
	defer C.free(unsafe.Pointer(cf))
	ct := C.CString(continuation)
	defer C.free(unsafe.Pointer(ct))
	cp := C.CString(proxy)
	defer C.free(unsafe.Pointer(cp))

	var hs C.int32_t
	if hideShorts {
		hs = 1
	}

	res := C.ytcore_search_page(cq, cf, ct, hs, cp)
	return decodeEnvelope[models.SearchPage](res)
}

func FetchRSS(channelIDs []string, proxy string) ([]models.VideoItem, error) {
	if err := checkStrings(proxy); err != nil {
		return nil, err
	}
	if len(channelIDs) == 0 {
		return []models.VideoItem{}, nil
	}
	payload, err := json.Marshal(channelIDs)
	if err != nil {
		return nil, err
	}
	cids := C.CString(string(payload))
	defer C.free(unsafe.Pointer(cids))
	cp := C.CString(proxy)
	defer C.free(unsafe.Pointer(cp))

	res := C.ytcore_fetch_rss(cids, cp)
	return decodeEnvelope[[]models.VideoItem](res)
}

func FetchSponsorBlock(videoID string, categories []string, proxy string) ([]models.SponsorSegment, error) {
	if err := checkStrings(videoID, proxy); err != nil {
		return nil, err
	}
	catsJSON, err := json.Marshal(categories)
	if err != nil {
		return nil, err
	}
	cvid := C.CString(videoID)
	defer C.free(unsafe.Pointer(cvid))
	ccats := C.CString(string(catsJSON))
	defer C.free(unsafe.Pointer(ccats))
	cp := C.CString(proxy)
	defer C.free(unsafe.Pointer(cp))

	res := C.ytcore_sponsorblock(cvid, ccats, cp)
	return decodeEnvelope[[]models.SponsorSegment](res)
}

func RenderPreview(url, cacheKey, cacheDir string, width, height uint32, protocol, proxy string) (models.PreviewResult, error) {
	if err := checkStrings(url, cacheKey, cacheDir, protocol, proxy); err != nil {
		return models.PreviewResult{}, err
	}
	cu := C.CString(url)
	defer C.free(unsafe.Pointer(cu))
	ck := C.CString(cacheKey)
	defer C.free(unsafe.Pointer(ck))
	cd := C.CString(cacheDir)
	defer C.free(unsafe.Pointer(cd))
	cproto := C.CString(protocol)
	defer C.free(unsafe.Pointer(cproto))
	cp := C.CString(proxy)
	defer C.free(unsafe.Pointer(cp))

	res := C.ytcore_render_preview(cu, ck, cd, C.uint32_t(width), C.uint32_t(height), cproto, cp)
	return decodeEnvelope[models.PreviewResult](res)
}

func ResolveChannel(input, proxy string) (string, error) {
	if err := checkStrings(input, proxy); err != nil {
		return "", err
	}
	ref := C.CString(input)
	defer C.free(unsafe.Pointer(ref))
	cp := C.CString(proxy)
	defer C.free(unsafe.Pointer(cp))
	return decodeEnvelope[string](C.ytcore_resolve_channel(ref, cp))
}
