#!/usr/bin/env python3
# -*- coding: utf-8 -*-

import re

# Read the file
with open('copypasta/graph_tree.go', 'r', encoding='utf-8') as f:
    content = f.read()

# Dicționar de traduceri (doar primele 1200 linii)
translations = [
    # Comentariul mare de la început
    (r'注：这里的代码偏向于数据结构，其余的树上统计类算法见 dp\.go 中的树形 DP 部分',
     r'Notă: Codul de aici se concentrează pe structuri de date. Pentru algoritmi de statistică pe arbore, vezi secțiunea DP pe arbore din dp.go'),

    (r'从特殊到一般：先思考一条链的情况，然后逐渐增加分支来思考一般的情况',
     r'De la specific la general: Gândește mai întâi cazul unui lanț, apoi adaugă treptat ramuri pentru a considera cazul general'),

    (r'树上问题怎么枚举右维护左？考虑两个节点是祖孙关系还是非祖孙关系',
     r'Cum să enumerezi pe dreapta menținând stânga în problemele pe arbore? Consideră dacă două noduri sunt în relație de strămoș-descendent sau nu'),

    (r'NOTE: 对于有根树的题，可以考虑加上 g\[0\] = append\(g\[0\], -1\) 来简化代码',
     r'NOTE: Pentru probleme cu arbori cu rădăcină, poți adăuga g[0] = append(g[0], -1) pentru a simplifica codul'),

    (r'NOTE: 由于树上任意两点间的路径等价于两条点到根的路径的对称差，处理一些树上异或的问题可以往这个方向思考',
     r'NOTE: Deoarece calea dintre oricare două puncte pe arbore echivalează cu diferența simetrică a două căi de la puncte la rădăcină, gândește-te în această direcție pentru probleme cu XOR pe arbore'),

    (r'NOTE: 注意特判整棵树只有一条边的情况，此时两个叶结点对应同一条边',
     r'NOTE: Atenție la cazul special când arborele are o singură muchie, în acest caz cele două frunze corespund aceleiași muchii'),

    (r'NOTE: 一些树上点对问题，可以从「每条边所能产生的贡献」来思考',
     r'NOTE: Pentru probleme de perechi de noduri pe arbore, poți gândi din perspectiva „contribuției pe care o poate produce fiecare muchie"'),

    (r'NOTE: 节点数小于 √n 的同层节点对不超过 n√n，节点数大于 √n 的层的数量小于 √n 个',
     r'NOTE: Numărul de perechi de noduri de pe același nivel cu mai puțin de √n noduri nu depășește n√n, iar numărul de niveluri cu mai mult de √n noduri este mai mic de √n'),

    (r'NOTE: 树上两点的关系：v 和 w 相等【特判】、v 是 w 的祖先、w 是 v 的祖先、其它（v 和 w 在两棵不同子树中）',
     r'NOTE: Relația dintre două noduri pe arbore: v și w sunt egale [caz special], v este strămoș al lui w, w este strămoș al lui v, altul (v și w sunt în doi subarborii diferiți)'),

    (r'NOTE: 记录从 x 到根的路径上的每个点到 x 的距离，就可以从 y 走到根的路径上，找到到 x 的距离，从而求出 y 到 x 的距离',
     r'NOTE: Înregistrând distanța de la fiecare punct la x pe calea de la x la rădăcină, poți găsi distanța până la x pe calea de la y la rădăcină și astfel să calculezi distanța de la y la x'),

    (r'随机树有期望 n/2 个叶子节点',
     r'Arborii aleatori au în medie n/2 noduri frunză'),

    (r'简单 DFS', r'DFS simplu'),
    (r'1300 树分成尽量少的链', r'1300 Împarte arborele în cât mai puține lanțuri'),
    (r'巧妙 DFS', r'DFS ingenios'),
    (r'树上路径计数', r'Numărarea căilor pe arbore'),
    (r'黑白染色', r'Colorare alb-negru'),
    (r'利用递归栈快速标记祖先节点', r'Utilizarea stivei recursive pentru a marca rapid nodurile strămoși'),
    (r'树上统计（从下往上）典型题', r'Problema tipică de statistică pe arbore \(de jos în sus\)'),
    (r'不错的构造', r'Construcție bună'),
    (r'分类讨论的好题', r'Problemă bună cu discuție de cazuri'),
    (r'树上贪心', r'Greedy pe arbore'),
    (r'树上路径异或', r'XOR pe căi în arbore'),
    (r'树上移动 move on tree', r'Mișcare pe arbore \(move on tree\)'),
    (r'前序中序构造二叉树 \+ 判定是否合法', r'Construirea unui arbore binar din preordine și inordine \+ validare'),
    (r'树的最小表示：复杂度分析', r'Reprezentarea minimă a arborelui: Analiza complexității'),
    (r'其它', r'Altele'),

    # Tree hash
    (r'// 树哈希 Hashing root trees', r'// Hash pentru arbori \(Hashing root trees\)'),
    (r'// 判断是否为对称树（可以调整儿子顺序）', r'// Verifică dacă arborele este simetric \(se pot ajusta ordinea fiilor\)'),
    (r'// 如果后面用不到 ids 可以去掉', r'// Poate fi omis dacă ids nu este folosit ulterior'),
    (r'id = len\(tid\) // 从 0 开始', r'id = len\(tid\) // Începe de la 0'),

    # Tree isomorphism
    (r'// 树同构', r'// Izomorfism de arbori'),
    (r'// AHU 算法', r'// Algoritmul AHU'),
    (r'// todo hashing 的一些正确姿势', r'// todo Tehnici corecte pentru hashing'),
    (r'// 与换根 DP 结合：', r'// Combinat cu DP cu schimbare de rădăcină:'),
    (r'参考代码', r'Cod de referință'),

    # Path
    (r'// DFS: 树上两点路径', r'// DFS: Calea dintre două noduri pe arbore'),
    (r'// 反向寻找', r'// Căutare inversă'),

    # Move1
    (r'// 预处理从 v 到 w 走一步的节点 move1\[v\]\[w\]',
     r'// Preprocesare: nodul move1\[v\]\[w\] reprezintă nodul pe care îl atingem făcând un pas de la v spre w'),
    (r'// 定义 v 到 v 走一步的节点为 v',
     r'// Se definește că nodul atins făcând un pas de la v la v este v'),

    # upDis
    (r'// 返回每个点 v 往上到 fa 再到其他点的最远距离',
     r'// Returnează distanța maximă de la fiecare punct v în sus la fa și apoi la alte puncte'),
    (r'// 需要维护每个点的最大深度和次大深度',
     r'// Trebuie să menținem adâncimea maximă și a doua cea mai mare adâncime pentru fiecare punct'),
    (r'// 另见 dp\.go 中的「换根 DP · 其二」',
     r'// Vezi și „DP cu schimbare de rădăcină · Varianta 2" din dp\.go'),
    (r'downDis\[v\] = tuple\{fi, se, fw\} // 往下最长链、次长链、最长链要经过 v 的儿子 w',
     r'downDis\[v\] = tuple\{fi, se, fw\} // Lanțul cel mai lung în jos, al doilea cel mai lung, fiul w prin care trece lanțul cel mai lung'),

    # depthSize
    (r'// 两个基本信息：节点深度和子树大小',
     r'// Două informații de bază: adâncimea nodului și dimensiunea subarborelui'),
    (r'// 节点深度：', r'// Adâncimea nodului:'),
    (r'// - 深度与祖先：v 是 w 的祖先，当且仅当 dep\[v\]\+dist\(v,w\)=dep\[w\]',
     r'// - Adâncime și strămoși: v este strămoș al lui w dacă și numai dacă dep\[v\]\+dist\(v,w\)=dep\[w\]'),
    (r'// - 与 DFS 序结合，可以表达子树在某个深度上的一段信息（见 tree\.inOutTimestamp）',
     r'// - Combinat cu ordinea DFS, poate exprima informații despre un subarbore la o anumită adâncime \(vezi tree\.inOutTimestamp\)'),
    (r'// - 直径 中心（见 tree\.diameter）',
     r'// - Diametru și centru \(vezi tree\.diameter\)'),
    (r'// 子树大小：', r'// Dimensiunea subarborelui:'),
    (r'// - 与 DFS 序结合，把子树转化成区间（见 tree\.dfnOrder）',
     r'// - Combinat cu ordinea DFS, transformă subarborele în interval \(vezi tree\.dfnOrder\)'),
    (r'// - 重心 点分治（见 tree\.findCentroid 等）',
     r'// - Centroid și point divide-and-conquer \(vezi tree\.findCentroid etc\.\)'),
    (r'// - 重链剖分（见 tree\.heavyLightDecomposition）',
     r'// - Heavy-Light Decomposition \(vezi tree\.heavyLightDecomposition\)'),
    (r'// - 用于计算每条边对所有路径产生的贡献',
     r'// - Folosit pentru a calcula contribuția fiecărei muchii la toate căile'),
    (r'// 离线好题', r'// Problemă bună offline'),
    (r'// 这题的在线写法是把相同深度的 dfn 放入同一组（同组内的 dfn 是有序的），对于一棵子树的某个深度，在该组中必对应着连续的一段 dfn，二分即可找到',
     r'// Abordarea online pentru această problemă este să pui dfn-urile de aceeași adâncime în același grup \(dfn-urile din același grup sunt sortate\), pentru o anumită adâncime a unui subarbore, în grupul respectiv corespunde un segment continuu de dfn-uri, care poate fi găsit prin căutare binară'),
    (r'maxDep := make\(\[\]int, len\(g\)\) // EXTRA: 子树最大深度',
     r'maxDep := make\(\[\]int, len\(g\)\) // EXTRA: Adâncimea maximă a subarborelui'),
    (r'// EXTRA: 一种贪心策略是，将 g\[v\] 按照 maxDep 从大到小排序',
     r'// EXTRA: O strategie greedy este să sortezi g\[v\] după maxDep în ordine descrescătoare'),
]

# Apply translations line by line for first 1200 lines
lines = content.split('\n')
for i in range(min(1200, len(lines))):
    for pattern, replacement in translations:
        lines[i] = re.sub(pattern, replacement, lines[i])

# Write back
result = '\n'.join(lines)
with open('copypasta/graph_tree.go', 'w', encoding='utf-8') as f:
    f.write(result)

print("Traduceri aplicate cu succes!")
