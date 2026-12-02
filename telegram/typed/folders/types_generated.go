package folders

import core "github.com/i-execute/GTG/telegram/tltyped"

type MethodFoldersEditPeerFolders_6847D0AB struct {
	FFolderPeers1 []core.Value
}

func (*MethodFoldersEditPeerFolders_6847D0AB) TLID() uint32   { return 0x6847d0ab }
func (*MethodFoldersEditPeerFolders_6847D0AB) TLName() string { return "folders.editPeerFolders" }
func NewMethodFoldersEditPeerFolders_6847D0AB() *MethodFoldersEditPeerFolders_6847D0AB {
	return &MethodFoldersEditPeerFolders_6847D0AB{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "folders.editPeerFolders", Constructor: 0x6847d0ab, Result: "Updates", Function: true, Fields: []core.Field{{Name: "folder_peers", Type: "Vector<InputFolderPeer>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodFoldersEditPeerFolders_6847D0AB{} }); err != nil {
		return err
	}
	return nil
}
