package serializer

import (
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// func ProtoBufToJson(message proto.Message) (string, error) {
// 	marshaler := jsonpb.Marshaler{
// 		EnumsAsInts:  false,
// 		EmitDefaults: true,
// 		Indent:       " ",
// 		OrigName:     true,
// 	}

// 	return marshaler.MarshalToString(message)
// }

func ProtoBufToJson(message proto.Message) (string, error) {
	marshaler := protojson.MarshalOptions{
		EmitUnpopulated: true,  // same as EmitDefaults
		Indent:          " ",   // pretty print indentation
		UseProtoNames:   true,  // same as OrigName
		UseEnumNumbers:  false, // same as EnumsAsInts=false
	}

	b, err := marshaler.Marshal(message)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
