#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Script pentru traducerea comentariilor din chineză în română în fișierele Go.
Rulează: python3 translate_comments.py
"""

import os
import re
import glob
from pathlib import Path
import sys

# Dicționar de traduceri pentru termeni comuni
TRANSLATIONS = {
    # Termeni generali
    "动态规划": "Programare Dinamică",
    "贪心": "Greedy",
    "回溯": "Backtracking",
    "状态压缩": "Mască de Biți",
    "博弈": "Teoria Jocurilor",
    "图论": "Teoria Grafurilor",
    "拓扑排序": "Sortare Topologică",
    "最短路": "Drum Minim",
    "二分": "Căutare Binară",
    "前缀和": "Sumă Prefix",
    "后缀": "Sufix",
    "差分": "Diferență",
    "单调栈": "Stivă Monotonă",
    "滑动窗口": "Fereastră Glisantă",
    "双指针": "Doi Pointeri",
    "哈希": "Hash",
    "字典树": "Trie",
    "线段树": "Arbore de Segmente",
    "树状数组": "Arbore Fenwick",
    "并查集": "Union-Find",
    "深度优先搜索": "DFS",
    "广度优先搜索": "BFS",
    "最小生成树": "Arbore Minim de Acoperire",
    "最大流": "Flux Maxim",
    "最小费用流": "Flux de Cost Minim",
    "二分图": "Graf Bipartit",
    "匹配": "Potrivire",
    "质数": "Număr Prim",
    "因数": "Divizor",
    "最大公约数": "CMMDC",
    "最小公倍数": "CMMMC",
    "排列": "Permutare",
    "组合": "Combinare",
    "概率": "Probabilitate",
    "期望": "Așteptare",
    "位运算": "Operații pe Biți",
    "字符串": "String",
    "数组": "Array",
    "矩阵": "Matrice",
    "链表": "Listă",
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
    "排序": "Sortare",
    "查找": "Căutare",
    "遍历": "Traversare",
    "递归": "Recursie",
    "迭代": "Iterație",
    "模拟": "Simulare",
    "枚举": "Enumerare",
    "剪枝": "Tăiere",
    "记忆化": "Memoizare",
    "优化": "Optimizare",
    "复杂度": "Complexitate",
    "时间复杂度": "Complexitate Temporală",
    "空间复杂度": "Complexitate Spațială",
    "算法": "Algoritm",
    "数据结构": "Structură de Date",
    "输入": "Input",
    "输出": "Output",
    "返回": "Returnează",
    "结果": "Rezultat",
    "答案": "Răspuns",
    "方案": "Soluție",
    "思路": "Idee",
    "做法": "Abordare",
    "暴力": "Forță Brută",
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
    "满足": "Satisface",
    "条件": "Condiție",
    "限制": "Restricție",
    "约束": "Constrângere",
    "范围": "Interval",
    "区间": "Interval",
    "子数组": "Subarray",
    "子串": "Substring",
    "子序列": "Subsecvență",
    "前缀": "Prefix",
    "连续": "Consecutiv",
    "相邻": "Adiacent",
    "不同": "Diferit",
    "相同": "Identic",
    "相等": "Egal",
    "升序": "Crescător",
    "降序": "Descrescător",
    "递增": "Crescător",
    "递减": "Descrescător",
    "非递增": "Necrescător",
    "非递减": "Nedescrescător",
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
    "根": "Rădăcină",
    "对数": "Logaritm",
    "取模": "Modulo",
    "余数": "Rest",
    "商": "Cât",
    "和": "Sumă",
    "差": "Diferență",
    "积": "Produs",
    "比": "Raport",
    "平均": "Medie",
    "中位数": "Mediană",
    "众数": "Mod",
    "方差": "Varianță",
    "标准差": "Deviație Standard",
    "操作": "Operație",
    "步骤": "Pas",
    "过程": "Proces",
    "顺序": "Ordine",
    "逆序": "Ordine Inversă",
    "反转": "Inversare",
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
    "匹配": "Potrivire",
    "计算": "Calcul",
    "统计": "Statistică",
    "累加": "Acumulare",
    "累乘": "Multiplicare Acumulată",
    "初始化": "Inițializare",
    "边界": "Limită",
    "终止": "Terminare",
    "结束": "Sfârșit",
    "开始": "Început",
    "当前": "Curent",
    "下一个": "Următor",
    "上一个": "Anterior",
    "左": "Stânga",
    "右": "Dreapta",
    "顶": "Vârf",
    "底": "Bază",
    "首": "Prim",
    "尾": "Ultim",
    "中间": "Mijloc",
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
    "欧拉路径": "Cale Euleriană",
    "欧拉回路": "Circuit Eulerian",
    "哈密尔顿路径": "Cale Hamiltoniană",
    "哈密尔顿回路": "Circuit Hamiltonian",
    # Fraze comune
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
    "简单": "Simple",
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
    "构造": "Construiește",
    "维护": "Menține",
    "枚举": "Enumeră",
    "遍历": "Traversează",
    "扫描": "Scanează",
    "处理": "Procesează",
    "转换": "Convertește",
    "转化": "Transformă",
    "映射": "Mapează",
    "对应": "Corespunde",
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
    "为": "pentru",
    "与": "și",
    "或": "sau",
    "且": "și",
    "则": "atunci",
    "第": "al",
    "个": "",
    "次": "ori",
    "位": "",
    "种": "tipuri",
    "组": "grupuri",
    "对": "perechi",
    "行": "rânduri",
    "列": "coloane",
    "层": "niveluri",
}

def has_chinese(text):
    """Verifică dacă textul conține caractere chinezești."""
    return bool(re.search(r'[\u4e00-\u9fff]', text))

def translate_chinese_text(text):
    """Traducere simplă bazată pe dicționar."""
    result = text
    # Sortează după lungime descrescătoare pentru a traduce expresiile mai lungi mai întâi
    for chinese, romanian in sorted(TRANSLATIONS.items(), key=lambda x: -len(x[0])):
        result = result.replace(chinese, romanian)
    return result

def translate_comment(comment):
    """Traducere comentariu."""
    if not has_chinese(comment):
        return comment
    return translate_chinese_text(comment)

def process_file(filepath):
    """Procesează un fișier Go și traduce comentariile."""
    try:
        with open(filepath, 'r', encoding='utf-8') as f:
            content = f.read()

        if not has_chinese(content):
            return False

        original_content = content
        lines = content.split('\n')
        modified = False

        for i, line in enumerate(lines):
            # Procesare comentarii inline //
            if '//' in line and has_chinese(line):
                # Găsește poziția comentariului
                idx = line.find('//')
                code_part = line[:idx]
                comment_part = line[idx:]

                # Nu traduce URL-uri
                if 'http://' in comment_part or 'https://' in comment_part:
                    # Doar traduce partea fără URL
                    parts = re.split(r'(https?://[^\s]+)', comment_part)
                    translated_parts = []
                    for part in parts:
                        if part.startswith('http://') or part.startswith('https://'):
                            translated_parts.append(part)
                        else:
                            translated_parts.append(translate_comment(part))
                    translated_comment = ''.join(translated_parts)
                else:
                    translated_comment = translate_comment(comment_part)

                if translated_comment != comment_part:
                    lines[i] = code_part + translated_comment
                    modified = True

        if modified:
            new_content = '\n'.join(lines)

            # Procesare comentarii bloc /* */
            def replace_block_comment(match):
                comment = match.group(0)
                if has_chinese(comment):
                    return translate_comment(comment)
                return comment

            new_content = re.sub(r'/\*.*?\*/', replace_block_comment, new_content, flags=re.DOTALL)

            with open(filepath, 'w', encoding='utf-8') as f:
                f.write(new_content)
            return True

        return False
    except Exception as e:
        print(f"Eroare la procesarea {filepath}: {e}")
        return False

def main():
    """Funcția principală."""
    # Directoare de procesat
    directories = [
        '/Users/admin-dev/idei/codeforces-go/leetcode/weekly',
        '/Users/admin-dev/idei/codeforces-go/leetcode/biweekly',
        '/Users/admin-dev/idei/codeforces-go/leetcode/season',
    ]

    files_processed = 0
    files_modified = 0

    for directory in directories:
        if not os.path.exists(directory):
            continue

        # Pentru weekly, filtrează doar 300+
        if 'weekly' in directory:
            for contest_num in range(300, 500):
                contest_dir = os.path.join(directory, str(contest_num))
                if os.path.exists(contest_dir):
                    for go_file in glob.glob(os.path.join(contest_dir, '**', '*.go'), recursive=True):
                        files_processed += 1
                        if process_file(go_file):
                            files_modified += 1
                        if files_processed % 50 == 0:
                            print(f"Procesate: {files_processed}, Modificate: {files_modified}")
        else:
            # Pentru biweekly și season procesează tot
            for go_file in glob.glob(os.path.join(directory, '**', '*.go'), recursive=True):
                files_processed += 1
                if process_file(go_file):
                    files_modified += 1
                if files_processed % 50 == 0:
                    print(f"Procesate: {files_processed}, Modificate: {files_modified}")

    print(f"\n=== RAPORT FINAL ===")
    print(f"Total fișiere procesate: {files_processed}")
    print(f"Total fișiere modificate: {files_modified}")
    print(f"Fișiere fără modificări: {files_processed - files_modified}")

if __name__ == '__main__':
    main()
