#!/usr/bin/env python3
# -*- coding: utf-8 -*-

"""
Script pentru traducerea comentariilor chinezești în română în dp.go, liniile 1650-3300
"""

import re

# Dicționar de traduceri
translations = {
    # Comentarii specifice liniilor 1653-1670
    "按照 j%w 的结果，分组转移，rem 表示 remainder": "Conform rezultatului j%w, tranziție în grupuri, rem reprezintă restul",
    "为什么压缩维度了还可以正着枚举？因为转移来源都存到单调队列里面了，正序倒序都可以": "De ce putem enumera în ordine crescătoare după compresia dimensiunii? Deoarece toate sursele tranziției sunt stocate în coada monotonă, ordinea crescătoare sau descrescătoare funcționează",
    "并且这样相比倒着枚举，不需要先往队列里面塞 num 个数据，更加简洁": "Și astfel, comparativ cu enumerarea în ordine descrescătoare, nu trebuie să punem mai întâi num date în coadă, fiind mai simplu",
    "求最小这里改成 <=": "Pentru minim schimbă aici în <=",
    "及时去掉无用数据": "Elimină datele inutile la timp",
    "本质是查表法，q[0].maxF 就表示 f[(j-1)*w+r]-(j-1)*v, f[(j-2)*w+r]-(j-2)*v, …… 这些转移来源的最大值": "Esența este metoda de căutare în tabel, q[0].maxF reprezintă maximul acestor surse de tranziție: f[(j-1)*w+r]-(j-1)*v, f[(j-2)*w+r]-(j-2)*v, ……",
    "把物品个数视作两个 j 的差（前缀和思想）": "Consideră numărul de obiecte ca diferența dintre două j (gândire de sumă prefix)",
    "至多选 num 个物品": "Alege cel mult num obiecte",

    # Comentarii 1674-1703
    "多重背包 - 求方案数 - 前缀和优化": "Rucsac multiplu - număr de soluții - optimizare cu sumă prefix",
    "每个物品的体积都是 1": "Volumul fiecărui obiect este 1",
    "如果题目要求每种物品至少选一个，可以把每个 cnts[i] 都减一，maxW 减去 len(cnts)，这样就转换成了每种物品至少选 0 个的情况了": "Dacă problema cere selectarea a cel puțin unui obiect din fiecare tip, poți scădea 1 din fiecare cnts[i], scădea len(cnts) din maxW, transformând astfel problema în selectarea a cel puțin 0 obiecte din fiecare tip",
    "挑战 pp.68-69 多重集组合数": "Provocare pp.68-69 combinații multiset",
    "另见 math_comb.go 中的「多重集组合数」容斥做法": "Vezi și metoda de incluziune-excludere pentru \"combinații multiset\" în math_comb.go",
    "也可以用容斥": "se poate face și cu incluziune-excludere",
    "从 len(cnts) 种物品中选出【至多】maxW 个物品的方案数": "Numărul de modalități de a selecta【cel mult】maxW obiecte din len(cnts) tipuri de obiecte",
    "f[i+1][j] 表示从前 i 种物品中选【恰好】j 个物品的方案数（优化掉第一个维度）": "f[i+1][j] reprezintă numărul de modalități de a selecta【exact】j obiecte din primele i tipuri de obiecte (optimizează prima dimensiune)",
    "原地计算 f 的前缀和": "Calculează suma prefix a f pe loc",
    "计算子数组和": "Calculează suma subarray-ului",
    "可能会算出负数，所以最后返回的时候要调整一下": "Poate rezulta numere negative, așa că trebuie ajustat la întoarcere",

    # Comentarii 1705-1736
    "多重背包 - 求方案数 - 同余前缀和优化": "Rucsac multiplu - număr de soluții - optimizare cu sumă prefix modulo",
    "第 i 种物品有 c 个，每个物品的体积都是 x，记录在 cnt 中": "Tipul i de obiecte are c bucăți, fiecare obiect are volumul x, înregistrat în cnt",
    "total 表示背包容量": "total reprezintă capacitatea rucsacului",
    "同余前缀和": "Sumă prefix modulo",
    "f[j] 表示所选物品体积之和恰好为 j 的方案数": "f[j] reprezintă numărul de modalități în care suma volumelor obiectelor selectate este exact j",
    "注意 f[0]": "Atenție la f[0]",

    # Comentarii 1738-1762
    "分组背包·每组至多选一个（恰好选一个见后面）": "Rucsac pe grupuri · alege cel mult unul din fiecare grup (pentru exact unul vezi mai jos)",
    "至少": "cel puțin",
    "进一步优化": "optimizare ulterioară",
    "也可以用容斥或者生成函数做": "se poate face și cu incluziune-excludere sau funcții generatoare",
    "方案数（可以用前缀和优化）": "Număr de soluții (poate fi optimizat cu sumă prefix)",
    "这里 j 的初始值可以优化成前 i 个组的每组最大重量之和（但不能超过 maxW）": "Aici valoarea inițială a lui j poate fi optimizată la suma greutății maxime pe grup din primele i grupuri (dar nu poate depăși maxW)",
    "！如果 it.w 可能为 0 则需要用 f[2][] 来滚动（或者保证每组至多一个 0 且 0 在该组最前面）": "! Dacă it.w poate fi 0, trebuie să folosești f[2][] pentru rulare (sau asigură-te că fiecare grup are cel mult un 0 și 0 este în fața grupului)",

    # Comentarii 1764-1789
    "撤销计数": "Anulare numărare",
    "分组背包·每组恰好选一个": "Rucsac pe grupuri · alege exact unul din fiecare grup",
    "允许物品重量为 0": "Permite greutate 0 pentru obiecte",
    "与二分图染色结合": "Combinat cu colorarea grafului bipartit",
    "转换": "Transformare",
    "f[i][j] 表示能否从前 i 组物品中选出重量恰好为 j 的，且每组都恰好选一个物品": "f[i][j] indică dacă se poate selecta din primele i grupuri o greutate exact j, alegând exact un obiect din fiecare grup",
    "这里 j 的初始值可以优化至前 i 组的最大元素值之和": "Aici valoarea inițială a lui j poate fi optimizată la suma valorilor maxime ale primelor i grupuri",
    "由于我们是滚动数组的写法，f[i][j] 无法满足时要标记成 false": "Deoarece folosim array rulant, când f[i][j] nu poate fi satisfăcut, trebuie marcat ca false",
    "f[j] 表示从每组恰好选一个，能否凑成重量 j": "f[j] indică dacă alegând exact unul din fiecare grup, se poate obține greutatea j",

    # Comentarii 1791-1820
    "树上背包/树形背包/依赖背包": "Rucsac pe arbore / Rucsac arbore / Rucsac cu dependențe",
    "要求：对于每个选择的节点，其父节点一定要选": "Cerință: pentru fiecare nod selectat, nodul său părinte trebuie selectat",
    "等价表述：选一个包含根节点的连通块": "Descriere echivalentă: selectează o componentă conexă care conține nodul rădăcină",
    "返回一个长为 n+1 的数组 f，其中 f[i] 表示在树上选 i 个节点的最大价值和": "Returnează un array de lungime n+1, unde f[i] reprezintă suma maximă a valorilor la selectarea a i noduri în arbore",
    "要求：子树 DP 数组长度 = O(子树大小)": "Cerință: lungimea array-ului DP pentru subarbore = O(dimensiunea subarborelui)",
    "时间复杂度 O(n^2)": "Complexitate temporală O(n^2)",
    "横看成岭侧成峰，（转成二叉树看）对于每个节点，转移次数是左右子树大小的乘积": "Privit din perspective diferite, (văzut ca arbore binar) pentru fiecare nod, numărul de tranziții este produsul dimensiunilor subarborelui stâng și drept",
    "所以每个点对会贡献（且只在 LCA 处贡献）一个转移，所以总的转移次数是 O(n^2)": "Deci fiecare pereche de noduri va contribui (și doar la LCA) o tranziție, astfel numărul total de tranziții este O(n^2)",
    "数据加强版": "versiune cu date întărite",
    "题解": "soluție",
    "有线电视网": "Rețea de televiziune prin cablu",
    "二叉苹果树": "Arbore binar cu mere",
    "重建道路": "Reconstruire drumuri",
    "分数规划": "Programare fracționară",
    "输出具体方案": "Afișează soluția concretă",

    # Comentarii 1822-1870
    "其一 · 朴素写法": "Primul · Abordare naivă",
    "这种写法父节点不选也可以": "Această abordare permite ca nodul părinte să nu fie selectat",
    "时间复杂度 O(n*maxW^2)": "Complexitate temporală O(n*maxW^2)",
    "至多 maxW": "Cel mult maxW",
    "恰好的写法见后面": "Abordarea pentru exact vezi mai jos",
    "汇总 v 的儿子 w 的 fw": "Agregă fw al fiilor lui v, w",
    "计算从 v 的所有儿子子树 w 中，能得到的 value 总和的最大值": "Calculează valoarea maximă totală obținută din toate subarborii fiilor lui v, w",
    "这个过程不考虑 v 怎么选": "Acest proces nu consideră cum să selectăm v",
    "枚举遍历过的子树（包括 w）至多装 j": "Enumeră subarborii traversați (inclusiv w) pentru a încărca cel mult j",
    "枚举子树 w 至多装 jw": "Enumeră subarborele w pentru a încărca cel mult jw",
    "那么前面遍历过的所有子树，至多装 j-jw": "Atunci toți subarborii traversați anterior, încarcă cel mult j-jw",
    "相当于把一个体积为 jw，价值为 r=fw[jw] 的物品装入 subF": "Echivalent cu punerea unui obiect de volum jw și valoare r=fw[jw] în subF",
    "然后考虑 v 怎么选": "Apoi consideră cum să selectăm v",
    "如果不选 v，留给子树的容量为 j，直接从 r=subF[j] 转移过来": "Dacă nu selectăm v, capacitatea rămasă pentru subarbori este j, tranziție directă din r=subF[j]",
    "如果选 v，留给子树的容量为 j-wt": "Dacă selectăm v, capacitatea rămasă pentru subarbori este j-wt",
    "只能不选": "Poate doar să nu selectăm",
}

def translate_file(input_path, output_path):
    """Citește fișierul, traduce comentariile și salvează rezultatul"""
    with open(input_path, 'r', encoding='utf-8') as f:
        content = f.read()

    # Aplică traducerile
    for chinese, romanian in translations.items():
        content = content.replace(chinese, romanian)

    with open(output_path, 'w', encoding='utf-8') as f:
        f.write(content)

    print(f"Traducere completă! Fișierul a fost salvat în {output_path}")

if __name__ == "__main__":
    input_file = "/Users/admin-dev/idei/codeforces-go/copypasta/dp.go"
    output_file = "/Users/admin-dev/idei/codeforces-go/copypasta/dp.go"
    translate_file(input_file, output_file)
