package emulator

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	mbapLen    = 7   // MBAP header: transaction(2) protocol(2) length(2) unit(1)
	maxPDUSize = 253 // Modbus spec: PDU <= 253 bytes
	maxReadQty = 125 // Modbus spec: max registers per read (0x7B)
)

const (
	fcReadHolding = 3
	fcReadInput   = 4
)

const (
	exIllegalFunction    = 0x01
	exIllegalDataAddress = 0x02
	exIllegalDataValue   = 0x03
	exGatewayTargetFail  = 0x0B
)

type Request struct {
	TransactionID uint16
	UnitID        uint8
	FunctionCode  uint8
	StartReg      uint16
	Quantity      uint16
}

var (
	errBadProtoID = errors.New("protocol id must be zero")
	errBadSize    = errors.New("bad length field")
	errShortFrame = errors.New("short frame")
)

func ParseRequest(r io.Reader) (*Request, error) {
	head := make([]byte, mbapLen)
	if _, err := io.ReadFull(r, head); err != nil {
		return nil, fmt.Errorf("read MBAP header: %w", err)
	}

	req := &Request{
		TransactionID: binary.BigEndian.Uint16(head[0:2]),
		UnitID:        head[6],
	}

	protoID := binary.BigEndian.Uint16(head[2:4])
	bodyLen := int(binary.BigEndian.Uint16(head[4:6]))

	if protoID != 0 {
		return nil, errBadProtoID
	}
	if bodyLen < 2 || bodyLen > maxPDUSize+1 {
		return nil, errBadSize
	}

	pdu := make([]byte, bodyLen-1)
	if _, err := io.ReadFull(r, pdu); err != nil {
		return nil, fmt.Errorf("read PDU: %w", err)
	}

	req.FunctionCode = pdu[0]
	if req.FunctionCode == fcReadHolding || req.FunctionCode == fcReadInput {
		if len(pdu) < 5 {
			return nil, errShortFrame
		}
		req.StartReg = binary.BigEndian.Uint16(pdu[1:3])
		req.Quantity = binary.BigEndian.Uint16(pdu[3:5])
	}

	return req, nil
}

func EncodeReadResponse(req *Request, regs []uint16) []byte {
	pdu := make([]byte, 2+len(regs)*2)
	pdu[0] = req.FunctionCode
	pdu[1] = byte(len(regs) * 2)
	for i, v := range regs {
		binary.BigEndian.PutUint16(pdu[2+i*2:], v)
	}
	return withMBAP(req, pdu)
}

func EncodeException(req *Request, code uint8) []byte {
	return withMBAP(req, []byte{req.FunctionCode | 0x80, code})
}

func withMBAP(req *Request, pdu []byte) []byte {
	adu := make([]byte, 0, mbapLen+len(pdu))
	adu = binary.BigEndian.AppendUint16(adu, req.TransactionID)
	adu = binary.BigEndian.AppendUint16(adu, 0) // protocol id is always zero
	adu = binary.BigEndian.AppendUint16(adu, uint16(len(pdu)+1))
	adu = append(adu, req.UnitID)
	return append(adu, pdu...)
}
