package vkClient

import "testing"

func TestNormalizeUploadURL(t *testing.T) {
	in := `https:\/\/pu.vk.com\/c903225\/upload.php?act=add_doc`
	want := "https://pu.vk.com/c903225/upload.php?act=add_doc"
	if got := normalizeUploadURL(in); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}