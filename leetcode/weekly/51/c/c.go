package main

// În concurs era graf neorientat, aici se implementează graf orientat
// Update (2017-09-26):
//   We have overhauled the problem description + test cases and specified clearly the graph is an undirected graph.
//   For the directed graph follow up please see Redundant Connection II).
//   We apologize for any inconvenience caused.
// O(nlogn) Union-Find
func findRedundantDirectedConnection(edges [][]int) (redundantEdge []int) {
	numNodes := len(edges)
	uf := newUnionFind(numNodes + 1)
	parent := make([]int, numNodes+1) // parent[i] reprezintă părintele nodului i
	for i := range parent {
		parent[i] = i
	}

	var conflictEdge, cycleEdge []int
	for _, edge := range edges {
		from, to := edge[0], edge[1]
		if parent[to] != to { // nodul to are doi părinți
			conflictEdge = edge
		} else {
			parent[to] = from
			if uf.find(from) == uf.find(to) { // from și to sunt deja conectate
				cycleEdge = edge
			} else {
				uf.union(from, to)
			}
		}
	}

	// Dacă nu există un nod cu doi părinți, atunci muchia suplimentară creează un ciclu
	if conflictEdge == nil {
		return cycleEdge
	}
	// conflictEdge[1] are doi părinți, unul dintre ei formează muchia suplimentară
	// Deoarece conectăm în ordinea edges, dacă s-a format un ciclu înainte de conflictEdge, muchia suplimentară e în ciclu
	// Altfel, muchia suplimentară este conflictEdge
	if cycleEdge != nil {
		return []int{parent[conflictEdge[1]], conflictEdge[1]}
	}
	return conflictEdge
}

type unionFind struct {
	ancestor []int
}

func newUnionFind(n int) unionFind {
	ancestor := make([]int, n)
	for i := 0; i < n; i++ {
		ancestor[i] = i
	}
	return unionFind{ancestor}
}

func (uf unionFind) find(x int) int {
	if uf.ancestor[x] != x {
		uf.ancestor[x] = uf.find(uf.ancestor[x])
	}
	return uf.ancestor[x]
}

func (uf unionFind) union(from, to int) {
	uf.ancestor[uf.find(from)] = uf.find(to)
}
