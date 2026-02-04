#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Script complet pentru traducerea comentariilor din chineză în română.
Procesează toate fișierele din weekly 300+, biweekly și season.

Rulare: python3 traducere_completa.py
"""

import os
import re
import glob
import sys

# Dicționar extins de traduceri
TRANSLATIONS = {
    # Concepte algoritmice
    "动态规划": "Programare Dinamică",
    "贪心": "Greedy",
    "回溯": "Backtracking",
    "状态压缩": "Mască de Biți",
    "博弈": "Teoria Jocurilor",
    "图论": "Teoria Grafurilor",
    "拓扑排序": "Sortare Topologică",
    "最短路": "Drum Minim",
    "二分": "Căutare Binară",
    "二分查找": "Căutare Binară",
    "前缀和": "Sumă Prefix",
    "后缀": "Sufix",
    "差分": "Diferență",
    "差分数组": "Array de Diferențe",
    "单调栈": "Stivă Monotonă",
    "单调队列": "Coadă Monotonă",
    "滑动窗口": "Fereastră Glisantă",
    "双指针": "Doi Pointeri",
    "哈希表": "Tabelă Hash",
    "哈希": "Hash",
    "字典树": "Trie",
    "前缀树": "Trie",
    "线段树": "Arbore de Segmente",
    "树状数组": "Arbore Fenwick",
    "并查集": "Union-Find",
    "深度优先搜索": "Căutare în Adâncime",
    "广度优先搜索": "Căutare în Lățime",
    "最小生成树": "Arbore Minim de Acoperire",
    "最大流": "Flux Maxim",
    "最小费用流": "Flux de Cost Minim",
    "二分图": "Graf Bipartit",
    "匹配": "Potrivire",
    "质数": "Număr Prim",
    "素数": "Număr Prim",
    "质因数": "Factor Prim",
    "质因数分解": "Descompunere în Factori Primi",
    "分解质因数": "Descompunere în Factori Primi",
    "因数": "Divizor",
    "因子": "Factor",
    "约数": "Divizor",
    "最大公约数": "CMMDC",
    "最小公倍数": "CMMMC",
    "排列": "Permutare",
    "组合": "Combinare",
    "组合数": "Număr Combinatorial",
    "概率": "Probabilitate",
    "期望": "Valoare Așteptată",
    "位运算": "Operații pe Biți",

    # Structuri de date
    "数组": "Array",
    "字符串": "String",
    "矩阵": "Matrice",
    "链表": "Listă Înlănțuită",
    "队列": "Coadă",
    "栈": "Stivă",
    "堆": "Heap",
    "树": "Arbore",
    "二叉树": "Arbore Binar",
    "搜索树": "Arbore de Căutare",
    "平衡树": "Arbore Echilibrat",
    "红黑树": "Arbore Roșu-Negru",
    "跳表": "Skip List",
    "优先队列": "Coadă de Prioritate",

    # Operații
    "排序": "Sortare",
    "查找": "Căutare",
    "遍历": "Traversare",
    "递归": "Recursie",
    "迭代": "Iterație",
    "模拟": "Simulare",
    "枚举": "Enumerare",
    "剪枝": "Tăiere",
    "记忆化": "Memoizare",
    "记忆化搜索": "Căutare cu Memoizare",
    "优化": "Optimizare",

    # Complexitate
    "复杂度": "Complexitate",
    "时间复杂度": "Complexitate Temporală",
    "空间复杂度": "Complexitate Spațială",

    # Termeni generali
    "算法": "Algoritm",
    "数据结构": "Structură de Date",
    "输入": "Input",
    "输出": "Output",
    "返回": "Returnează",
    "结果": "Rezultat",
    "答案": "Răspuns",
    "方案": "Soluție",
    "方法": "Metodă",
    "思路": "Idee",
    "做法": "Abordare",
    "暴力": "Forță Brută",
    "暴力枚举": "Enumerare prin Forță Brută",

    # Măsurători
    "长度": "Lungime",
    "大小": "Dimensiune",
    "数量": "Număr",
    "个数": "Cantitate",
    "总和": "Sumă Totală",
    "总数": "Total",
    "最大": "Maxim",
    "最小": "Minim",
    "最优": "Optim",
    "最多": "Cel mult",
    "最少": "Cel puțin",
    "不超过": "Nu depășește",
    "不少于": "Nu mai puțin de",
    "至少": "Cel puțin",
    "至多": "Cel mult",

    # Condiții
    "满足": "Satisface",
    "条件": "Condiție",
    "限制": "Restricție",
    "约束": "Constrângere",
    "范围": "Interval",
    "区间": "Interval",

    # Subsecvențe și șiruri
    "子数组": "Subarray",
    "子串": "Substring",
    "子序列": "Subsecvență",
    "前缀": "Prefix",
    "后缀": "Sufix",
    "连续": "Consecutiv",
    "相邻": "Adiacent",
    "不同": "Diferit",
    "相同": "Identic",
    "相等": "Egal",

    # Ordine
    "升序": "Crescător",
    "降序": "Descrescător",
    "递增": "Crescător",
    "递减": "Descrescător",
    "非递增": "Necrescător",
    "非递减": "Nedescrescător",
    "排序": "Sortare",
    "逆序": "Ordine Inversă",
    "顺序": "Ordine",

    # Numere
    "正数": "Număr Pozitiv",
    "负数": "Număr Negativ",
    "奇数": "Număr Impar",
    "偶数": "Număr Par",
    "整数": "Întreg",
    "小数": "Decimal",
    "分数": "Fracție",
    "比例": "Raport",
    "倍数": "Multiplu",
    "平方": "Pătrat",
    "立方": "Cub",
    "幂": "Putere",
    "指数": "Exponent",
    "根": "Rădăcină",
    "对数": "Logaritm",
    "取模": "Modulo",
    "余数": "Rest",
    "商": "Cât",

    # Operații matematice
    "和": "Sumă",
    "差": "Diferență",
    "积": "Produs",
    "比": "Raport",
    "平均": "Medie",
    "平均数": "Medie",
    "中位数": "Mediană",
    "众数": "Mod",
    "方差": "Varianță",
    "标准差": "Deviație Standard",

    # Acțiuni
    "操作": "Operație",
    "步骤": "Pas",
    "过程": "Proces",
    "反转": "Inversare",
    "翻转": "Inversare",
    "交换": "Schimbare",
    "移动": "Mutare",
    "删除": "Ștergere",
    "插入": "Inserare",
    "添加": "Adăugare",
    "替换": "Înlocuire",
    "修改": "Modificare",
    "更新": "Actualizare",
    "合并": "Îmbinare",
    "分割": "Divizare",
    "分组": "Grupare",
    "划分": "Partiționare",
    "选择": "Selectare",
    "判断": "Verificare",
    "比较": "Comparare",
    "计算": "Calcul",
    "统计": "Statistică",
    "累加": "Acumulare",
    "累乘": "Multiplicare Acumulată",
    "初始化": "Inițializare",
    "预处理": "Pre-calculare",
    "处理": "Procesează",

    # Poziții
    "边界": "Limită",
    "终止": "Terminare",
    "结束": "Sfârșit",
    "开始": "Început",
    "当前": "Curent",
    "下一个": "Următor",
    "上一个": "Anterior",
    "左": "Stânga",
    "右": "Dreapta",
    "上": "Sus",
    "下": "Jos",
    "顶": "Vârf",
    "底": "Bază",
    "首": "Prim",
    "尾": "Ultim",
    "中间": "Mijloc",

    # Graf și arbore
    "根节点": "Nod Rădăcină",
    "叶节点": "Nod Frunză",
    "父节点": "Nod Părinte",
    "子节点": "Nod Copil",
    "兄弟节点": "Nod Frate",
    "祖先": "Strămoș",
    "后代": "Descendent",
    "路径": "Cale",
    "环": "Ciclu",
    "边": "Muchie",
    "节点": "Nod",
    "顶点": "Vârf",
    "权重": "Greutate",
    "权值": "Valoare",
    "代价": "Cost",
    "距离": "Distanță",
    "深度": "Adâncime",
    "高度": "Înălțime",
    "层": "Nivel",
    "度": "Grad",
    "入度": "Grad Interior",
    "出度": "Grad Exterior",
    "连通": "Conectat",
    "强连通": "Puternic Conectat",
    "弱连通": "Slab Conectat",
    "有向图": "Graf Orientat",
    "无向图": "Graf Neorientat",
    "完全图": "Graf Complet",
    "稀疏图": "Graf Rar",
    "稠密图": "Graf Dens",
    "子图": "Subgraf",
    "生成树": "Arbore de Acoperire",
    "割点": "Punct de Articulație",
    "割边": "Punte",
    "桥": "Punte",
    "欧拉路径": "Cale Euleriană",
    "欧拉回路": "Circuit Eulerian",
    "哈密尔顿路径": "Cale Hamiltoniană",
    "哈密尔顿回路": "Circuit Hamiltonian",

    # Fraze și conectori
    "注意": "Atenție",
    "提示": "Sugestie",
    "示例": "Exemplu",
    "样例": "Exemplu",
    "说明": "Explicație",
    "解释": "Explicație",
    "备注": "Notă",
    "参考": "Referință",
    "见": "Vezi",
    "同": "Similar cu",
    "类似": "Similar",
    "相关": "Relacionat",
    "等价": "Echivalent",
    "即": "adică",
    "也就是说": "Cu alte cuvinte",
    "换句话说": "Cu alte cuvinte",
    "因此": "Prin urmare",
    "所以": "Deci",
    "但是": "Dar",
    "然而": "Totuși",
    "如果": "Dacă",
    "否则": "Altfel",
    "当": "Când",
    "对于": "Pentru",
    "关于": "Despre",
    "由于": "Deoarece",
    "根据": "Conform",
    "按照": "Conform",
    "通过": "Prin",
    "利用": "Folosind",
    "使用": "Folosind",
    "采用": "Folosind",
    "维护": "Menține",
    "保持": "Menține",
    "保证": "Garantează",
    "确保": "Asigură",
    "避免": "Evită",
    "防止": "Previne",
    "需要": "Necesită",
    "要求": "Cerință",
    "可以": "Poate",
    "能够": "Poate",
    "应该": "Ar trebui",
    "必须": "Trebuie",
    "不能": "Nu poate",
    "无法": "Nu poate",
    "容易": "Ușor",
    "简单": "Simplu",
    "复杂": "Complex",
    "困难": "Dificil",
    "显然": "Evident",
    "明显": "Evident",
    "容易看出": "Este ușor de văzut",
    "不难发现": "Nu este greu de observat",
    "可以得到": "Putem obține",
    "可以发现": "Putem observa",
    "考虑": "Consideră",
    "假设": "Presupune",
    "设": "Fie",
    "令": "Fie",
    "定义": "Definește",
    "表示": "Reprezintă",
    "记": "Notează",
    "记为": "Notat ca",
    "构造": "Construiește",
    "扫描": "Scanează",
    "转换": "Convertește",
    "转化": "Transformă",
    "映射": "Mapează",
    "映射到": "Se mapează la",
    "对应": "Corespunde",

    # Operatori logici
    "等于": "Este egal cu",
    "大于": "Mai mare decât",
    "小于": "Mai mic decât",
    "大于等于": "Mai mare sau egal cu",
    "小于等于": "Mai mic sau egal cu",
    "不等于": "Diferit de",
    "属于": "Aparține",
    "包含": "Conține",
    "存在": "Există",
    "任意": "Orice",
    "所有": "Toate",
    "每个": "Fiecare",
    "某个": "Un anumit",
    "唯一": "Unic",
    "多个": "Multiple",
    "任何": "Orice",
    "没有": "Niciun",
    "有": "Are",
    "是": "Este",
    "不是": "Nu este",
    "在": "În",
    "从": "De la",
    "到": "La",
    "中": "în",
    "内": "în",
    "为": "pentru",
    "与": "și",
    "或": "sau",
    "且": "și",
    "则": "atunci",
    "否": "nu",

    # Măsurători
    "第": "al",
    "个": "",
    "次": "ori",
    "位": "",
    "种": "tipuri",
    "组": "grupuri",
    "对": "perechi",
    "行": "rânduri",
    "列": "coloane",

    # Fraze comune în comentarii
    "跳过当前数位": "Sări cifra curentă",
    "跳过": "Sări",
    "不在": "Nu este în",
    "在...中": "În",
    "空子序列": "Subsecvență vidă",
    "空": "Vid",
    "顶点编号从": "Numerotarea vârfurilor începe de la",
    "方便计算": "Pentru calcule mai ușoare",
    "下标": "Indice",
    "整合到": "Integrează în",
    "相比": "Comparativ cu",
    "避免扩容": "Evită extinderea",
    "按...排序": "Sortează după",
    "只比较": "Compară doar",
    "个字符": "caracter",
    "的大小": "",
    "可以用": "Poate folosi",
    "但是要慢一些": "Dar este mai lentă",
    "至多": "Cel mult",
    "相加": "Adunate",
    "的数位和": "Suma cifrelor lui",
    "每个数位": "Fiecare cifră",
    "左边找": "Găsește în stânga",
    "也为": "Cu",
    "等于": "Egală cu",
    "最大元素": "Elementul maxim",
    "特判": "Caz special",
    "最特殊的情况": "Cazul special",
    "全是": "Conține doar",
    "如果填了": "Dacă s-au completat",
    "则可以填": "Se poate completa",
    "还可以": "Mai poate",
    "变成": "Pentru",
    "奇回文串": "Palindrom impar",
    "添加": "Adaugă",
    "镜像部分": "Partea oglindită",
    "分解": "Descompunere",
    "之后": "După",
    "后": "După",
    "算一个": "Contează ca una",
    "选": "Alege",
    "不选": "Nu alege",
    "找到": "Găsește",
    "元素和": "Suma elementelor",
    "不超过": "≤",
    "的子序列": "Subsecvențe cu suma",
    "在...的末尾": "La sfârșitul",
    "末尾": "Sfârșit",
    "下一个": "Următorul",
    "添加/替换": "Adăugare/Înlocuire",
    "替换": "Înlocuiește",
    "为": "Cu",
    "的末尾元素": "Ultimul element al",
    "这里有": "Aici avem",
    "这会导致": "Ceea ce poate face",
    "可能是": "",
    "非负": "Non-negativ",
    "恰好在第": "Exact în ziua",
    "天得知": "Au aflat",
    "秘密的人数": "Secretul",
    "秘密的人": "Persoanele care au aflat secretul",
    "会在第": "Vor în zilele",
    "天分享": "Împărtăși",
    "秘密": "Secretul",
    "统计": "Numără",
    "在第": "În ziua",
    "天没有忘记": "Nu au uitat",
    "的人数": "",
    "没有忘记": "Nu au uitat",
    "人数": "Persoanele",
    "加上": "După adăugarea",
    "后": "",
    "表示": "Reprezintă",
    "数位": "Cifră",
    "编号从": "Începe de la",
    "稳定排序": "Sortare stabilă",
    "感兴趣的": "Cei interesați",
    "小伙伴": "",
    "可以来": "Pot să",
    "关注": "Urmărească",
    "一波": "",
    "下午": "",
    "点": "",
    "在": "Pe",
    "直播讲": "Live prezentând",
    "周赛的题目": "Problemele de la Weekly Contest",
    "数位和": "Suma cifrelor",
    "数字": "Cifre",
}

def has_chinese(text):
    """Verifică dacă textul conține caractere chinezești."""
    return bool(re.search(r'[\u4e00-\u9fff]', text))

def translate_text(text):
    """Traducere bazată pe dicționar cu substituții multiple."""
    result = text
    # Sortează după lungime descrescătoare pentru a traduce expresiile mai lungi mai întâi
    sorted_translations = sorted(TRANSLATIONS.items(), key=lambda x: -len(x[0]))

    for chinese, romanian in sorted_translations:
        if chinese in result:
            result = result.replace(chinese, romanian)

    return result

def process_file(filepath):
    """Procesează un fișier Go și traduce comentariile chinezești."""
    try:
        with open(filepath, 'r', encoding='utf-8') as f:
            content = f.read()

        # Verifică dacă are chineză
        if not has_chinese(content):
            return False

        lines = content.split('\n')
        modified = False

        # Procesare linie cu linie
        for i, line in enumerate(lines):
            if has_chinese(line):
                original_line = line

                # Tratare specială pentru URL-uri
                if 'http://' in line or 'https://' in line:
                    # Păstrează URL-urile neschimbate
                    parts = re.split(r'(https?://[^\s)]+)', line)
                    translated_parts = []
                    for part in parts:
                        if part.startswith('http://') or part.startswith('https://'):
                            translated_parts.append(part)
                        else:
                            if has_chinese(part):
                                translated_parts.append(translate_text(part))
                            else:
                                translated_parts.append(part)
                    lines[i] = ''.join(translated_parts)
                else:
                    lines[i] = translate_text(line)

                if lines[i] != original_line:
                    modified = True

        # Salvează fișierul dacă a fost modificat
        if modified:
            new_content = '\n'.join(lines)
            with open(filepath, 'w', encoding='utf-8') as f:
                f.write(new_content)
            return True

        return False

    except Exception as e:
        print(f"❌ Eroare la {filepath}: {e}", file=sys.stderr)
        return False

def main():
    """Funcția principală."""
    print("=" * 80)
    print("SCRIPT DE TRADUCERE COMENTARII CHINEZĂ → ROMÂNĂ")
    print("=" * 80)
    print()

    base_dir = os.path.dirname(os.path.abspath(__file__))

    # Configurare directoare
    directories = [
        (os.path.join(base_dir, 'leetcode/weekly'), 'Weekly 300-499', range(300, 500)),
        (os.path.join(base_dir, 'leetcode/biweekly'), 'Biweekly (toate)', None),
        (os.path.join(base_dir, 'leetcode/season'), 'Season (toate)', None),
    ]

    total_processed = 0
    total_modified = 0

    for base_path, label, contest_range in directories:
        if not os.path.exists(base_path):
            print(f"⚠️  Directorul {base_path} nu există, se omite.")
            continue

        print(f"\n📂 Procesare: {label}")
        print("-" * 80)

        section_processed = 0
        section_modified = 0

        if contest_range:
            # Pentru weekly, procesează doar contestele specificate
            for contest_num in contest_range:
                contest_dir = os.path.join(base_path, str(contest_num))
                if os.path.exists(contest_dir):
                    for go_file in glob.glob(os.path.join(contest_dir, '**', '*.go'), recursive=True):
                        section_processed += 1
                        total_processed += 1
                        if process_file(go_file):
                            section_modified += 1
                            total_modified += 1
                            print(f"  ✓ Tradus: {os.path.relpath(go_file, base_dir)}")

                        # Progress update la fiecare 100 fișiere
                        if total_processed % 100 == 0:
                            print(f"\n  📊 Progress: {total_processed} fișiere procesate, {total_modified} modificate\n")
        else:
            # Pentru biweekly și season, procesează tot
            for go_file in glob.glob(os.path.join(base_path, '**', '*.go'), recursive=True):
                section_processed += 1
                total_processed += 1
                if process_file(go_file):
                    section_modified += 1
                    total_modified += 1
                    print(f"  ✓ Tradus: {os.path.relpath(go_file, base_dir)}")

                # Progress update la fiecare 100 fișiere
                if total_processed % 100 == 0:
                    print(f"\n  📊 Progress: {total_processed} fișiere procesate, {total_modified} modificate\n")

        print(f"\n  Secțiune {label}: {section_modified}/{section_processed} fișiere modificate")

    # Raport final
    print("\n" + "=" * 80)
    print("📊 RAPORT FINAL")
    print("=" * 80)
    print(f"  Total fișiere procesate:  {total_processed:>6}")
    print(f"  Total fișiere modificate: {total_modified:>6}")
    print(f"  Fișiere fără modificări:  {total_processed - total_modified:>6}")
    print("=" * 80)
    print("\n✅ Procesare completă!")

if __name__ == '__main__':
    try:
        main()
    except KeyboardInterrupt:
        print("\n\n⚠️  Procesare întreruptă de utilizator.")
        sys.exit(1)
    except Exception as e:
        print(f"\n\n❌ Eroare fatală: {e}", file=sys.stderr)
        sys.exit(1)
