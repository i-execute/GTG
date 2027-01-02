// MTProto wire-level envelope declarations omitted or commented out in mtproto.tl.
rpc_result#f35c6d01 req_msg_id:long result:string = RpcResult;
msg_container#73f1f8dc messages:vector<%Message> = MessageContainer;
msg_copy#e06046b2 orig_message:Message = MessageCopy;
gzip_packed#3072cfa1 packed_data:string = GzipPacked;

// Service operations implemented manually by TDLib. Restore them only when
// the same declaration is actually present or commented in the wire source.
destroy_session_ok#e22045fc session_id:long = DestroySessionRes;
destroy_session_none#62d350c9 session_id:long = DestroySessionRes;
---functions---
ping#7abe77ec ping_id:long = Pong;
destroy_session#e7512126 session_id:long = DestroySessionRes;
