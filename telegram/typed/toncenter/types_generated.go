package toncenter

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedToncenterApiResponse interface {
	core.Value
	isBoxedToncenterApiResponse()
}
type BoxedToncenterStreamingUrl interface {
	core.Value
	isBoxedToncenterStreamingUrl()
}

type ConstructorToncenterApiResponse_AC8DFE19 struct {
	FResponse1 core.Value
}

func (*ConstructorToncenterApiResponse_AC8DFE19) TLID() uint32                 { return 0xac8dfe19 }
func (*ConstructorToncenterApiResponse_AC8DFE19) TLName() string               { return "toncenter.apiResponse" }
func (*ConstructorToncenterApiResponse_AC8DFE19) isBoxedToncenterApiResponse() {}
func NewConstructorToncenterApiResponse_AC8DFE19() *ConstructorToncenterApiResponse_AC8DFE19 {
	return &ConstructorToncenterApiResponse_AC8DFE19{}
}

type MethodToncenterGetStreamingUrl_CDAF63C7 struct {
}

func (*MethodToncenterGetStreamingUrl_CDAF63C7) TLID() uint32   { return 0xcdaf63c7 }
func (*MethodToncenterGetStreamingUrl_CDAF63C7) TLName() string { return "toncenter.getStreamingUrl" }
func NewMethodToncenterGetStreamingUrl_CDAF63C7() *MethodToncenterGetStreamingUrl_CDAF63C7 {
	return &MethodToncenterGetStreamingUrl_CDAF63C7{}
}

type MethodToncenterPerformApiRequest_8D7BDD61 struct {
	FFlags1    uint32
	FPost2     bool
	FEndpoint3 core.String
	FQuery4    *core.String
	FPayload5  *core.String
}

func (*MethodToncenterPerformApiRequest_8D7BDD61) TLID() uint32 { return 0x8d7bdd61 }
func (*MethodToncenterPerformApiRequest_8D7BDD61) TLName() string {
	return "toncenter.performApiRequest"
}
func NewMethodToncenterPerformApiRequest_8D7BDD61() *MethodToncenterPerformApiRequest_8D7BDD61 {
	return &MethodToncenterPerformApiRequest_8D7BDD61{}
}

type ConstructorToncenterStreamingUrl_19887601 struct {
	FUrl1     core.String
	FExpires2 int32
}

func (*ConstructorToncenterStreamingUrl_19887601) TLID() uint32                  { return 0x19887601 }
func (*ConstructorToncenterStreamingUrl_19887601) TLName() string                { return "toncenter.streamingUrl" }
func (*ConstructorToncenterStreamingUrl_19887601) isBoxedToncenterStreamingUrl() {}
func NewConstructorToncenterStreamingUrl_19887601() *ConstructorToncenterStreamingUrl_19887601 {
	return &ConstructorToncenterStreamingUrl_19887601{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "toncenter.apiResponse", Constructor: 0xac8dfe19, Result: "toncenter.ApiResponse", Function: false, Fields: []core.Field{{Name: "response", Type: "DataJSON", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorToncenterApiResponse_AC8DFE19{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "toncenter.getStreamingUrl", Constructor: 0xcdaf63c7, Result: "toncenter.StreamingUrl", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodToncenterGetStreamingUrl_CDAF63C7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "toncenter.performApiRequest", Constructor: 0x8d7bdd61, Result: "toncenter.ApiResponse", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "post", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "endpoint", Type: "string", Flag: -1, Index: 2}, {Name: "query", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "payload", Type: "flags.2?string", Flag: 2, Index: 4}}}, func() core.Value { return &MethodToncenterPerformApiRequest_8D7BDD61{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "toncenter.streamingUrl", Constructor: 0x19887601, Result: "toncenter.StreamingUrl", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "expires", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorToncenterStreamingUrl_19887601{} }); err != nil {
		return err
	}
	return nil
}
