package serializer

import (
	"fmt"
	"os"

	"google.golang.org/protobuf/proto"
)

func WriteProtoBufToJson(message proto.Message, fileName string) error {
	data, err := ProtoBufToJson(message)
	if err != nil {
		return fmt.Errorf("cannot marshal proto message to json: %w", err)
	}

	err = os.WriteFile(fileName, []byte(data), 8644)
	if err != nil {
		return fmt.Errorf("cannot write json data to file: %w", err)
	}

	return nil
}

func WriteProtoBufToBinaryFile(message proto.Message, fileName string) error {

	data, err := proto.Marshal(message)
	if err != nil {
		return fmt.Errorf("can't marshal proto message to binary: %w", err)
	}

	err = os.WriteFile(fileName, data, 8644)
	if err != nil {
		return fmt.Errorf("can not write binary data to file: %w", err)
	}

	return nil

}

func ReadProtoBufFromBinaryFile(message proto.Message, fileName string) error {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return fmt.Errorf("cannot read Binary data from file: %w", err)
	}

	fmt.Println("-----data ----------- :", data)

	err = proto.Unmarshal(data, message)
	if err != nil {
		return fmt.Errorf("cannot unmarshal binary data to proto message: %w", err)
	}

	return nil
}
