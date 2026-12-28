package s2

// Long4 returns the fourth long-task workload: new tasks under the long set's rules, written by
// new authors with the earlier sets' blindness, for the graduation reading the maintainer asked
// for on issue 326 (Amendment 29). Its tasks have Set "long" and keep the long set's limits.
// Tasks, Acceptance, Long, Long2, Long3 and their hashes do not cover it.
func Long4() []Task {
	var out []Task
	for _, group := range [][]func() Task{long4A, long4B, long4C} {
		for _, task := range group {
			out = append(out, task())
		}
	}
	return out
}

// Long4Hash returns the SHA-256 of the canonical JSON of Long4.
func Long4Hash() string { return hashTasks(Long4()) }
