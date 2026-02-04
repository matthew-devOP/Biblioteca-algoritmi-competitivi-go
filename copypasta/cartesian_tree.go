package copypasta

/* Arbore Cartesian (Cartesian tree)
https://en.wikipedia.org/wiki/Cartesian_tree
https://oi-wiki.org/ds/cartesian-tree/
todo Câteva probleme https://www.luogu.com.cn/blog/AAAbbb123/di-ka-er-shu-xue-xi-bi-ji
Vezi și Stivă Monotonă monotone_stack.go

Template https://www.luogu.com.cn/problem/P5854 https://judge.yosupo.jp/problem/cartesian_tree
      https://www.luogu.com.cn/problem/P1377
https://codeforces.com/problemset/problem/1777/D 1900
https://codeforces.com/problemset/problem/1580/B 2600 Idee
*/

type ctNode struct {
	lr      [2]*ctNode
	id, val int
}

func buildCartesianTree(a []int) *ctNode {
	if len(a) == 0 {
		return nil
	}
	s := []*ctNode{}
	for i, v := range a {
		o := &ctNode{id: i, val: v}
		for len(s) > 0 {
			top := s[len(s)-1]
			if top.val < v {
				top.lr[1] = o
				break
			}
			o.lr[0] = top
			s = s[:len(s)-1]
		}
		s = append(s, o)
	}
	return s[0]
}

// Versiune fără pointeri, returnează indicii fiilor stânga/dreapta pentru fiecare nod
func buildCartesianTree2(a []int) [][2]int {
	n := len(a)
	lr := make([][2]int, n)
	for i := range lr {
		lr[i] = [2]int{-1, -1}
	}
	s := []int{}
	for i, v := range a {
		for len(s) > 0 {
			topI := s[len(s)-1]
			if a[topI] < v {
				lr[topI][1] = i
				break
			}
			lr[i][0] = topI
			s = s[:len(s)-1]
		}
		s = append(s, i)
	}
	return lr
}
