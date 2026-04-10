package goodycache

import "testing"

type sampleData struct {
	name    string
	email   string
	mobile  int
	address sampleDataChild
}

type sampleDataChild struct {
	city     string
	state    string
	country  string
	postcode string
	line1    string
	line2    string
}

var (
	dataMap = map[string]any{
		"name":   "Sifatul Rabbi",
		"email":  "sifatulrabbii@gmail.com",
		"mobile": 8801234567890,
		"address": map[string]string{
			"city":     "Dhaka",
			"state":    "Dhaka",
			"country":  "Bangladesh",
			"postcode": "1207",
			"line1":    "Mohammadpur, Chondrima Model Town",
			"line2":    "Road-9, Block-D",
		},
	}
	dataStruct sampleData = sampleData{
		name:   "Sifatul Rabbi",
		email:  "sifatulrabbii@gmail.com",
		mobile: 8801234567890,
		address: sampleDataChild{
			city:     "Dhaka",
			state:    "Dhaka",
			country:  "Bangladesh",
			postcode: "1207",
			line1:    "Mohammadpur, Chondrima Model Town",
			line2:    "Road-9, Block-D",
		},
	}
	dataNil *sampleData = nil
)

func TestCodec_Initialization(t *testing.T) {
	c := NewDefaultCodec(EncryptionBase64)
	if c.encryptionType != EncryptionBase64 {
		t.Fatalf("encryptionType should be %s but found %s\n",
			EncryptionBase64, c.encryptionType)
	}
}

func TestCodec_MarshalMapData(t *testing.T) {
	c := NewDefaultCodec(EncryptionBase64)
	encoded, err := c.Marshal(dataMap)
	if err != nil {
		t.Fatalf("Failed to marshal the map data %q\n", err)
	}
	if encoded == nil {
		t.Fatalf("The marshal call failed to return a valid string for map data\n")
	}
}

func TestCodec_MarshalStructData(t *testing.T) {
	c := NewDefaultCodec(EncryptionBase64)
	encoded, err := c.Marshal(dataStruct)
	if err != nil {
		t.Fatalf("Failed to marshal the struct data %q\n", err)
	}
	if encoded == nil {
		t.Fatalf("The marshal call failed to return a valid string for struct data\n")
	}
}

func TestCodec_MarshalNilData(t *testing.T) {
	c := NewDefaultCodec(EncryptionBase64)
	encoded, err := c.Marshal(dataNil)
	if err != nil {
		t.Fatalf("Failed to marshal the nil data %q\n", err)
	}
	if encoded == nil {
		t.Fatalf("The marshal call failed to return a valid string for nil data\n")
	}
}

func TestCodec_UnmarshalMapData(t *testing.T) {
	c := NewDefaultCodec(EncryptionBase64)
	encoded, _ := c.Marshal(dataMap)
	if encoded == nil {
		t.Fatalf("No valid string returned\n")
	}

	var decoded map[string]any
	if err := c.Unmarshal(*encoded, &decoded); err != nil {
		t.Fatalf("Failed to decode the encoded map data. Error: %q\n", err)
	}

	if decoded["name"] != dataMap["name"] {
		t.Fatalf("name mismatch: got %v, want %v", decoded["name"], dataMap["name"])
	}
	if decoded["email"] != dataMap["email"] {
		t.Fatalf("email mismatch: got %v, want %v", decoded["email"], dataMap["email"])
	}
	// json.Unmarshal decodes numbers as float64
	if int(decoded["mobile"].(float64)) != dataMap["mobile"] {
		t.Fatalf("mobile mismatch: got %v, want %v", decoded["mobile"], dataMap["mobile"])
	}
	addr := decoded["address"].(map[string]any)
	orig := dataMap["address"].(map[string]string)
	for k, want := range orig {
		if got, ok := addr[k]; !ok || got != want {
			t.Fatalf("address.%s mismatch: got %v, want %v", k, got, want)
		}
	}
}

func TestCodec_UnmarshalStructData(t *testing.T) {
	c := NewDefaultCodec(EncryptionBase64)
	encoded, _ := c.Marshal(dataStruct)
	if encoded == nil {
		t.Fatalf("No valid string returned\n")
	}

	var decoded sampleData
	if err := c.Unmarshal(*encoded, &decoded); err != nil {
		t.Fatalf("Failed to decode the encoded map data. Error: %q\n", err)
	}

	if decoded.name != dataStruct.name {
		t.Fatalf("name mismatch: got %q, want %q", decoded.name, dataStruct.name)
	}
	if decoded.email != dataStruct.email {
		t.Fatalf("email mismatch: got %q, want %q", decoded.email, dataStruct.email)
	}
	if decoded.mobile != dataStruct.mobile {
		t.Fatalf("mobile mismatch: got %d, want %d", decoded.mobile, dataStruct.mobile)
	}
	if decoded.address.city != dataStruct.address.city {
		t.Fatalf("address.city mismatch: got %q, want %q", decoded.address.city, dataStruct.address.city)
	}
	if decoded.address.state != dataStruct.address.state {
		t.Fatalf("address.state mismatch: got %q, want %q", decoded.address.state, dataStruct.address.state)
	}
	if decoded.address.country != dataStruct.address.country {
		t.Fatalf("address.country mismatch: got %q, want %q", decoded.address.country, dataStruct.address.country)
	}
	if decoded.address.postcode != dataStruct.address.postcode {
		t.Fatalf("address.postcode mismatch: got %q, want %q", decoded.address.postcode, dataStruct.address.postcode)
	}
	if decoded.address.line1 != dataStruct.address.line1 {
		t.Fatalf("address.line1 mismatch: got %q, want %q", decoded.address.line1, dataStruct.address.line1)
	}
	if decoded.address.line2 != dataStruct.address.line2 {
		t.Fatalf("address.line2 mismatch: got %q, want %q", decoded.address.line2, dataStruct.address.line2)
	}
}

func TestCodec_UnmarshalNilData(t *testing.T) {
	c := NewDefaultCodec(EncryptionBase64)
	encoded, _ := c.Marshal(dataStruct)
	if encoded == nil {
		t.Fatalf("No valid string returned\n")
	}

	var decoded *sampleData
	if err := c.Unmarshal(*encoded, &decoded); err != nil {
		t.Fatalf("Failed to decode the encoded map data. Error: %q\n", err)
	}

	if decoded != nil {
		t.Fatalf("The nil data is corrupted after decoding.\n")
	}
}
