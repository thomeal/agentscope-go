package s2

// Long3 returns the third long-task workload: new tasks under the long set's rules, written by
// new authors with the second set's blindness, for the graduation reading on merged code
// (Amendment 26). Its tasks have Set "long" and keep the long set's limits. Tasks, Acceptance,
// Long, Long2 and their hashes do not cover it.
func Long3() []Task {
	var out []Task
	for _, group := range [][]func() Task{long3A, long3B, long3C} {
		for _, task := range group {
			out = append(out, task())
		}
	}
	return out
}

// Long3Hash returns the SHA-256 of the canonical JSON of Long3.
func Long3Hash() string { return hashTasks(Long3()) }
