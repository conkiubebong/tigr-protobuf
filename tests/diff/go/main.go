// Differential harness against google.golang.org/protobuf. Usage: go run . <workdir>
// Reads cases.txt, raw.txt, utf8.txt; writes go_cases.txt, go_raw.txt, go_utf8.txt.
package main

import (
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

var (
	everything protoreflect.MessageDescriptor
	nested     protoreflect.MessageDescriptor
	empty      protoreflect.MessageDescriptor
)

func field(name string, num int32, t descriptorpb.FieldDescriptorProto_Type, repeated bool, typeName string) *descriptorpb.FieldDescriptorProto {
	label := descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL
	if repeated {
		label = descriptorpb.FieldDescriptorProto_LABEL_REPEATED
	}
	f := &descriptorpb.FieldDescriptorProto{
		Name:   proto.String(name),
		Number: proto.Int32(num),
		Type:   t.Enum(),
		Label:  label.Enum(),
	}
	if typeName != "" {
		f.TypeName = proto.String(typeName)
	}
	return f
}

func buildDescriptors() {
	T := descriptorpb.FieldDescriptorProto_Type(0)
	_ = T
	const (
		tInt32    = descriptorpb.FieldDescriptorProto_TYPE_INT32
		tInt64    = descriptorpb.FieldDescriptorProto_TYPE_INT64
		tUint32   = descriptorpb.FieldDescriptorProto_TYPE_UINT32
		tUint64   = descriptorpb.FieldDescriptorProto_TYPE_UINT64
		tSint32   = descriptorpb.FieldDescriptorProto_TYPE_SINT32
		tSint64   = descriptorpb.FieldDescriptorProto_TYPE_SINT64
		tBool     = descriptorpb.FieldDescriptorProto_TYPE_BOOL
		tFixed32  = descriptorpb.FieldDescriptorProto_TYPE_FIXED32
		tFixed64  = descriptorpb.FieldDescriptorProto_TYPE_FIXED64
		tSfixed32 = descriptorpb.FieldDescriptorProto_TYPE_SFIXED32
		tSfixed64 = descriptorpb.FieldDescriptorProto_TYPE_SFIXED64
		tFloat    = descriptorpb.FieldDescriptorProto_TYPE_FLOAT
		tDouble   = descriptorpb.FieldDescriptorProto_TYPE_DOUBLE
		tString   = descriptorpb.FieldDescriptorProto_TYPE_STRING
		tBytes    = descriptorpb.FieldDescriptorProto_TYPE_BYTES
		tMessage  = descriptorpb.FieldDescriptorProto_TYPE_MESSAGE
	)
	fdp := &descriptorpb.FileDescriptorProto{
		Name:    proto.String("everything.proto"),
		Package: proto.String("diff"),
		Syntax:  proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: proto.String("Nested"), Field: []*descriptorpb.FieldDescriptorProto{
				field("x", 1, tInt32, false, ""),
				field("y", 2, tString, false, ""),
			}},
			{Name: proto.String("Everything"), Field: []*descriptorpb.FieldDescriptorProto{
				field("a", 1, tInt32, false, ""),
				field("b", 2, tInt64, false, ""),
				field("c", 3, tUint32, false, ""),
				field("d", 4, tUint64, false, ""),
				field("e", 5, tSint32, false, ""),
				field("f", 6, tSint64, false, ""),
				field("g", 7, tBool, false, ""),
				field("h", 8, tFixed32, false, ""),
				field("i", 9, tFixed64, false, ""),
				field("j", 10, tSfixed32, false, ""),
				field("k", 11, tSfixed64, false, ""),
				field("l", 12, tFloat, false, ""),
				field("m", 13, tDouble, false, ""),
				field("n", 14, tString, false, ""),
				field("o", 15, tBytes, false, ""),
				field("p", 16, tMessage, false, ".diff.Nested"),
				field("q", 17, tInt32, true, ""),
				field("r", 18, tString, true, ""),
				field("s", 19, tDouble, true, ""),
				field("t", 20, tSint64, true, ""),
				field("u", 21, tFixed32, true, ""),
				field("v", 22, tUint64, true, ""),
				field("w", 23, tFloat, true, ""),
			}},
			{Name: proto.String("Empty")},
		},
	}
	file, err := protodesc.NewFile(fdp, nil)
	if err != nil {
		panic(err)
	}
	everything = file.Messages().ByName("Everything")
	nested = file.Messages().ByName("Nested")
	empty = file.Messages().ByName("Empty")
}

func unhex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

func rawInput(s string) []byte {
	if s == "-" {
		return []byte{}
	}
	return unhex(s)
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func fd(num int) protoreflect.FieldDescriptor { return everything.Fields().ByNumber(protoreflect.FieldNumber(num)) }

func parseList(v string) []string {
	if v == "" {
		return nil
	}
	return strings.Split(v, ",")
}

func f32of(s string) float32 { return math.Float32frombits(uint32(must(strconv.ParseUint(s, 16, 32)))) }
func f64of(s string) float64 { return math.Float64frombits(must(strconv.ParseUint(s, 16, 64))) }

func parseSpec(spec string) *dynamicpb.Message {
	m := dynamicpb.NewMessage(everything)
	for _, tok := range strings.Fields(spec) {
		kv := strings.SplitN(tok, "=", 2)
		k, v := kv[0], kv[1]
		num := int(k[0]-'a') + 1
		f := fd(num)
		switch k {
		case "a", "e", "j":
			m.Set(f, protoreflect.ValueOfInt32(int32(must(strconv.ParseInt(v, 10, 32)))))
		case "b", "f", "k":
			m.Set(f, protoreflect.ValueOfInt64(must(strconv.ParseInt(v, 10, 64))))
		case "c", "h":
			m.Set(f, protoreflect.ValueOfUint32(uint32(must(strconv.ParseUint(v, 10, 32)))))
		case "d", "i":
			m.Set(f, protoreflect.ValueOfUint64(must(strconv.ParseUint(v, 10, 64))))
		case "g":
			m.Set(f, protoreflect.ValueOfBool(v == "1"))
		case "l":
			m.Set(f, protoreflect.ValueOfFloat32(f32of(v)))
		case "m":
			m.Set(f, protoreflect.ValueOfFloat64(f64of(v)))
		case "n":
			m.Set(f, protoreflect.ValueOfString(string(unhex(v))))
		case "o":
			m.Set(f, protoreflect.ValueOfBytes(unhex(v)))
		case "p":
			sub := m.Mutable(f).Message()
			for _, part := range parseList(v) {
				pv := strings.SplitN(part, ":", 2)
				switch pv[0] {
				case "x":
					sub.Set(nested.Fields().ByName("x"), protoreflect.ValueOfInt32(int32(must(strconv.ParseInt(pv[1], 10, 32)))))
				case "y":
					sub.Set(nested.Fields().ByName("y"), protoreflect.ValueOfString(string(unhex(pv[1]))))
				}
			}
		case "q":
			l := m.Mutable(f).List()
			for _, s := range parseList(v) {
				l.Append(protoreflect.ValueOfInt32(int32(must(strconv.ParseInt(s, 10, 32)))))
			}
		case "r":
			l := m.Mutable(f).List()
			for _, s := range strings.Split(v, ",") {
				l.Append(protoreflect.ValueOfString(string(unhex(s))))
			}
		case "s":
			l := m.Mutable(f).List()
			for _, s := range parseList(v) {
				l.Append(protoreflect.ValueOfFloat64(f64of(s)))
			}
		case "t":
			l := m.Mutable(f).List()
			for _, s := range parseList(v) {
				l.Append(protoreflect.ValueOfInt64(must(strconv.ParseInt(s, 10, 64))))
			}
		case "u":
			l := m.Mutable(f).List()
			for _, s := range parseList(v) {
				l.Append(protoreflect.ValueOfUint32(uint32(must(strconv.ParseUint(s, 10, 32)))))
			}
		case "v":
			l := m.Mutable(f).List()
			for _, s := range parseList(v) {
				l.Append(protoreflect.ValueOfUint64(must(strconv.ParseUint(s, 10, 64))))
			}
		case "w":
			l := m.Mutable(f).List()
			for _, s := range parseList(v) {
				l.Append(protoreflect.ValueOfFloat32(f32of(s)))
			}
		default:
			panic("bad spec key " + k)
		}
	}
	return m
}

func join(parts []string) string { return strings.Join(parts, ",") }

func specOf(m *dynamicpb.Message) string {
	var t []string
	add := func(s string) { t = append(t, s) }
	for _, k := range "abcdefghijklmnopqrstuvw" {
		num := int(k-'a') + 1
		f := fd(num)
		// presence: implicit scalars are "set" when non-zero by bits, as generated Go code does
		switch k {
		case 'a', 'e', 'j', 'b', 'f', 'k', 'c', 'h', 'd', 'i', 'g', 'n', 'o', 'p':
			if !m.Has(f) {
				continue
			}
		case 'l', 'm':
			// handled below
		default:
			if m.Get(f).List().Len() == 0 {
				continue
			}
		}
		v := m.Get(f)
		switch k {
		case 'a', 'e', 'j', 'b', 'f', 'k':
			add(fmt.Sprintf("%c=%d", k, v.Int()))
		case 'c', 'h', 'd', 'i':
			add(fmt.Sprintf("%c=%d", k, v.Uint()))
		case 'g':
			add("g=1")
		case 'l':
			if bits := math.Float32bits(float32(v.Float())); bits != 0 {
				add(fmt.Sprintf("l=%08x", bits))
			}
		case 'm':
			if bits := math.Float64bits(v.Float()); bits != 0 {
				add(fmt.Sprintf("m=%016x", bits))
			}
		case 'n':
			add("n=" + hex.EncodeToString([]byte(v.String())))
		case 'o':
			add("o=" + hex.EncodeToString(v.Bytes()))
		case 'p':
			sub := v.Message()
			var parts []string
			if sub.Has(nested.Fields().ByName("x")) {
				parts = append(parts, fmt.Sprintf("x:%d", sub.Get(nested.Fields().ByName("x")).Int()))
			}
			if sub.Has(nested.Fields().ByName("y")) {
				parts = append(parts, "y:"+hex.EncodeToString([]byte(sub.Get(nested.Fields().ByName("y")).String())))
			}
			add("p=" + join(parts))
		default:
			l := v.List()
			var parts []string
			for i := 0; i < l.Len(); i++ {
				e := l.Get(i)
				switch k {
				case 'q', 't':
					parts = append(parts, strconv.FormatInt(e.Int(), 10))
				case 'r':
					parts = append(parts, hex.EncodeToString([]byte(e.String())))
				case 's':
					parts = append(parts, fmt.Sprintf("%016x", math.Float64bits(e.Float())))
				case 'u', 'v':
					parts = append(parts, strconv.FormatUint(e.Uint(), 10))
				case 'w':
					parts = append(parts, fmt.Sprintf("%08x", math.Float32bits(float32(e.Float()))))
				}
			}
			add(fmt.Sprintf("%c=%s", k, join(parts)))
		}
	}
	return strings.Join(t, " ")
}

func linesOf(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	l := strings.Split(string(b), "\n")
	if len(l) > 0 && l[len(l)-1] == "" {
		l = l[:len(l)-1]
	}
	return l
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run . <workdir>")
		os.Exit(2)
	}
	work := os.Args[1]
	buildDescriptors()
	opts := proto.MarshalOptions{Deterministic: true}

	var out strings.Builder
	encMis, specMis := 0, 0
	cases := linesOf(work + "/cases.txt")
	for n, line := range cases {
		kv := strings.SplitN(line, "\t", 2)
		spec, tigr := kv[0], kv[1]
		m := parseSpec(spec)
		h := hex.EncodeToString(must(opts.Marshal(m)))
		if h != tigr {
			encMis++
			if encMis <= 20 {
				fmt.Printf("MISMATCH enc line %d: spec=%.200s\n  go  =%.200s\n  tigr=%.200s\n", n+1, spec, h, tigr)
			}
		}
		out.WriteString(h + "\n")
		d := dynamicpb.NewMessage(everything)
		if err := proto.Unmarshal(unhex(tigr), d); err != nil {
			specMis++
			if specMis <= 20 {
				fmt.Printf("MISMATCH decode line %d: %v\n", n+1, err)
			}
			continue
		}
		if s2 := specOf(d); s2 != spec {
			specMis++
			if specMis <= 20 {
				fmt.Printf("MISMATCH spec line %d: want=%.200s\n  got =%.200s\n", n+1, spec, s2)
			}
		}
	}
	must(0, os.WriteFile(work+"/go_cases.txt", []byte(out.String()), 0o644))
	fmt.Printf("go cases=%d enc_mismatch=%d spec_mismatch=%d\n", len(cases), encMis, specMis)

	out.Reset()
	raws := linesOf(work + "/raw.txt")
	for _, line := range raws {
		if err := proto.Unmarshal(rawInput(line), dynamicpb.NewMessage(empty)); err == nil {
			out.WriteString("OK\n")
		} else {
			out.WriteString("ERR\n")
		}
	}
	must(0, os.WriteFile(work+"/go_raw.txt", []byte(out.String()), 0o644))
	fmt.Printf("go raw=%d\n", len(raws))

	out.Reset()
	us := linesOf(work + "/utf8.txt")
	for _, line := range us {
		if err := proto.Unmarshal(unhex(line), dynamicpb.NewMessage(everything)); err == nil {
			out.WriteString("OK\n")
		} else {
			out.WriteString("ERR\n")
		}
	}
	must(0, os.WriteFile(work+"/go_utf8.txt", []byte(out.String()), 0o644))
	fmt.Printf("go utf8=%d\n", len(us))
}
