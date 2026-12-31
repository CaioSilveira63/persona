package bucket

// reserve is never filled, so the database can always be written.
const reserve = 512 << 20

// Room is how many bytes may still be written to the disk holding dir.
func Room(dir string) (int64, error) {
	n, err := free(dir)
	return max(0, n-reserve), err
}
