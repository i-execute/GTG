package schema

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/i-execute/GTG/internal/tlparse"
	"github.com/i-execute/GTG/tl"
)

var ErrValidate = errors.New("gtg: schema validation failed")

type Mode string

const (
	ModePinned  Mode = "pinned"
	ModeTrack   Mode = "track"
	ModeOffline Mode = "offline"
)

func ParseMode(value string) (Mode, error) {
	switch Mode(strings.ToLower(strings.TrimSpace(value))) {
	case "", ModePinned:
		return ModePinned, nil
	case ModeTrack:
		return ModeTrack, nil
	case ModeOffline:
		return ModeOffline, nil
	default:
		return "", fmt.Errorf("%w: unknown mode %q", ErrValidate, value)
	}
}

const DefaultTDLibVersionURL = "https://raw.githubusercontent.com/tdlib/td/master/td/telegram/Version.h"

type ValidateOptions struct {
	BuiltinLayer    int
	BuiltinDecls    int
	AllowLower      bool
	MinCRCRatio     float64
	MaxDeclarations int
	MinDeclarations int
	TDLibLayer      func(ctx context.Context) (int, error)
	SkipTDLib       bool
}

type Report struct {
	Layer        int
	BuiltinLayer int
	TDLibLayer   int
	TDLibChecked bool
	Declarations int
	Constructors int
	Methods      int
	CRCMatches   int
	CRCMismatch  int
	CRCRatio     float64
	Source       string
	Commit       string
	Warnings     []string
}

func (x ValidateOptions) normalized() ValidateOptions {
	if x.MinCRCRatio <= 0 {
		x.MinCRCRatio = 0.70
	}
	if x.MinDeclarations <= 0 {
		x.MinDeclarations = 1000
	}
	if x.MaxDeclarations <= 0 {
		x.MaxDeclarations = 20000
	}
	if x.TDLibLayer == nil {
		x.TDLibLayer = fetchTDLibLayer
	}
	return x
}

// maxBundleBytes mirrors two files at the DesktopLimits.MaxInput cap.
const maxBundleBytes = 16 << 20

func Validate(ctx context.Context, bundle DesktopBundle, options ValidateOptions) (Report, *tl.Schema, error) {
	options = options.normalized()
	report := Report{
		Layer:        bundle.Meta.Layer,
		BuiltinLayer: options.BuiltinLayer,
		Source:       bundle.Meta.Source,
		Commit:       bundle.Meta.Commit,
	}
	if ctx == nil || math.IsNaN(options.MinCRCRatio) || options.MinCRCRatio > 1 {
		return report, nil, ErrValidate
	}
	if err := ctx.Err(); err != nil {
		return report, nil, err
	}
	if bundle.Meta.Layer <= 0 || bundle.Meta.Layer > math.MaxInt32 {
		return report, nil, fmt.Errorf("%w: missing layer", ErrValidate)
	}
	if bundle.Meta.Layer < options.BuiltinLayer && !options.AllowLower {
		return report, nil, fmt.Errorf("%w: layer %d is below builtin layer %d (pass allow-lower to accept)", ErrValidate, bundle.Meta.Layer, options.BuiltinLayer)
	}
	if bundle.Meta.Layer < options.BuiltinLayer {
		report.Warnings = append(report.Warnings, fmt.Sprintf("accepting lower layer %d below builtin %d by explicit flag", bundle.Meta.Layer, options.BuiltinLayer))
	}
	if len(bundle.API) > maxBundleBytes || len(bundle.MTProto) > maxBundleBytes-len(bundle.API) {
		return report, nil, fmt.Errorf("%w: schema bundle exceeds size limit of %d bytes", ErrValidate, maxBundleBytes)
	}
	layer, err := layerFromTL(bundle.API)
	if err != nil || layer != bundle.Meta.Layer {
		return report, nil, fmt.Errorf("%w: API layer marker %d does not match metadata layer %d", ErrValidate, layer, bundle.Meta.Layer)
	}
	apiDeclarations, err := tlparse.Parse(bundle.API)
	if err != nil {
		return report, nil, fmt.Errorf("%w: api.tl: %v", ErrValidate, err)
	}
	mtDeclarations, err := tlparse.Parse(bundle.MTProto)
	if err != nil {
		return report, nil, fmt.Errorf("%w: mtproto.tl: %v", ErrValidate, err)
	}
	report.Declarations = len(apiDeclarations) + len(mtDeclarations)
	declarations := append(apiDeclarations, mtDeclarations...)
	for _, declaration := range declarations {
		if declaration.Function {
			report.Methods++
		} else {
			report.Constructors++
		}
	}
	if report.Declarations < options.MinDeclarations || report.Declarations > options.MaxDeclarations {
		return report, nil, fmt.Errorf("%w: declaration count %d outside [%d, %d]", ErrValidate, report.Declarations, options.MinDeclarations, options.MaxDeclarations)
	}
	value, err := tl.Build(declarations)
	if err != nil {
		return report, nil, fmt.Errorf("%w: %v", ErrValidate, err)
	}
	crc := CheckCRC(bundle.API, bundle.MTProto)
	report.CRCMatches = crc.Matches
	report.CRCMismatch = crc.Mismatch
	report.CRCRatio = crc.Ratio()
	if crc.Total == 0 || crc.Ratio() < options.MinCRCRatio {
		return report, nil, fmt.Errorf("%w: crc match ratio %.3f below %.3f (%d/%d)", ErrValidate, crc.Ratio(), options.MinCRCRatio, crc.Matches, crc.Total)
	}
	if err := ctx.Err(); err != nil {
		return report, nil, err
	}
	if bundle.Meta.Source == tdlibSource {
		if err := verifyTDLibBody(bundle); err != nil {
			return report, nil, err
		}
		report.TDLibLayer = bundle.Meta.Layer
	} else if !options.SkipTDLib {
		tdlibLayer, err := options.TDLibLayer(ctx)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return report, nil, ctxErr
		}
		if err != nil {
			report.Warnings = append(report.Warnings, fmt.Sprintf("tdlib cross-check unavailable: %v", err))
		} else {
			report.TDLibChecked = true
			report.TDLibLayer = tdlibLayer
			if tdlibLayer+5 < options.BuiltinLayer {
				return report, nil, fmt.Errorf("%w: tdlib layer %d below builtin %d", ErrValidate, tdlibLayer, options.BuiltinLayer)
			}
			if tdlibLayer < options.BuiltinLayer {
				report.Warnings = append(report.Warnings, fmt.Sprintf("tdlib layer %d trails builtin layer %d", tdlibLayer, options.BuiltinLayer))
			}
			if tdlibLayer > bundle.Meta.Layer {
				report.Warnings = append(report.Warnings, fmt.Sprintf("tdlib layer %d is ahead of desktop layer %d", tdlibLayer, bundle.Meta.Layer))
			}
		}
	}
	return report, value, nil
}

func BuildSchema(sources ...[]byte) (*tl.Schema, error) {
	return tl.ParseSchema(sources...)
}

func fetchTDLibLayer(ctx context.Context) (int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, DefaultTDLibVersionURL, nil)
	if err != nil {
		return 0, err
	}
	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("status %d", response.StatusCode)
	}
	data, err := readDesktopLimited(response.Body, 1<<20)
	if err != nil {
		return 0, err
	}
	return tlparse.Layer(data)
}
