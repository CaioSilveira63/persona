package links

import "testing"

func TestRewrite(t *testing.T) {
	in := "[a](/p/a.md) [b](/p/ab.md) [c](/p/a.md#x) [d](</p/a.md>) [e](https://x/p/a.md)"
	want := "[a](/q/n%20%281%29.md) [b](/p/ab.md) [c](/q/n%20%281%29.md#x) [d](</q/n%20%281%29.md>) [e](https://x/p/a.md)"
	if got := Rewrite(in, "p/a.md", "q/n (1).md"); got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	if got := Rewrite("[f](/p/sub/f.md)", "p", "z"); got != "[f](/z/sub/f.md)" {
		t.Fatal(got)
	}
}
