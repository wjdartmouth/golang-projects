package main

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/text/encoding/japanese"
)

func TestJapanPostCSV(t *testing.T) {
	const row = `13101,"100","1000001","トウキョウト","チヨダク","チヨダ","東京都","千代田区","千代田"`
	cp932, err := japanese.ShiftJIS.NewEncoder().String(row)
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{"UTF8": row, "UTF8 BOM": "\ufeff" + row, "CP932": cp932} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "KEN_ALL.CSV")
			if err := os.WriteFile(path, []byte(data+"\r\n"), 0600); err != nil {
				t.Fatal(err)
			}
			d := &PostalDB{byCode: make(map[string][]PostalRecord), byPref: make(map[string][]PostalRecord)}
			if err := d.loadFromCSV(path); err != nil {
				t.Fatal(err)
			}
			records, _ := d.lookup("1000001")
			if len(records) != 1 || records[0].PrefCode != "13" || records[0].FullAddress != "東京都千代田区千代田" {
				t.Fatalf("unexpected records %+v", records)
			}
			if got := d.search("チヨダク", 1); len(got) != 1 {
				t.Error("kana search failed")
			}
		})
	}
}
