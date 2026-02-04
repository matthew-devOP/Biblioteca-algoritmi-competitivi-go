#!/usr/bin/env python3
"""
Script pentru a traduce comentariile chinezești în română în fișierele Go.
"""

import os
import re
from pathlib import Path

# Dicționar cu traduceri comune
translations = {
    # Template-uri de test
    "无尽对拍 / 构造 hack 数据": "Comparare infinita / construire date hack",
    "提醒：如果对拍正确但没有 AC，请检查": "Atentie: Daca compararea este corecta dar nu ai AC, verifica",
    "你真的真的真的读对题了吗？": "Ai citit cu adevarat corect problema?",
    "是否搞错了输入输出（重新阅读题目中有关输入输出格式的说明）": "Ai gresit inputul/outputul (reciteste descrierea formatelor de intrare/iesire)",
    "是否有边界情况没考虑到": "Exista cazuri limita neluate in considerare?",
    "数据是否超过 int 最大值": "Datele depasesc valoarea maxima a int?",
    "若不是多测则 remove": "daca nu sunt teste multiple, elimina",
    "暴力算法": "Algoritm brute force",
    "有未读入的数据：": "Exista date necitite:",
    "先用 runBF 跑下样例，检查 runBF 是否正确": "Ruleaza mai intai runBF pe exemple pentru a verifica daca runBF este corect",
    "无尽检查输出是否正确 / 构造 hack 数据": "Verificare infinita daca outputul este corect / construire date hack",
    "通常用于 special judge 题目": "De obicei folosit pentru probleme cu special judge",
    "检查 myOutput 是否符合题目要求": "Verifica daca myOutput respecta cerintele problemei",
    "最好重新看一遍题目描述以免漏判": "Mai bine reciteste descrierea problemei pentru a evita omisiuni",
    "对于 special judge 的题目，可能还需要额外跑个暴力来检查 myOutput 是否满足最优解等": "Pentru probleme cu special judge, ar putea fi nevoie sa rulezi si un brute force pentru a verifica daca myOutput este solutia optimă",

    # Comentarii de cod
    "优化": "Optimizare",
    "思路": "Idee",
    "做法": "Metoda",
    "答案": "Raspuns",
    "枚举": "Enumerare",
    "维护": "Mentinere",
    "计算": "Calcul",
    "判断": "Verificare",
    "处理": "Procesare",
    "注意": "Atentie",
    "检查": "Verifica",
    "表示": "reprezinta",
    "包含": "include",
    "选择": "alege/alegem",
    "遍历": "parcurgere/traversare",
    "访问": "vizitare/vizitat",
    "搜索": "cautare",
    "查找": "cautare/gasire",
    "合并": "combinare",
    "分割": "impartire",
    "保证": "garantare/asigurare",
    "需要": "necesitate/trebuie",
    "可以": "poate/putem",
    "必须": "trebuie",
    "没有": "nu exista/nu avem",
    "已经": "deja",
    "剩下": "ramane/ramas",
    "后面": "in spate/ulterior",
    "前面": "in fata",
    "上面": "mai sus/deasupra",
    "下面": "mai jos/dedesubt",
    "左边": "stanga",
    "右边": "dreapta",
    "上下左右": "sus jos stanga dreapta",
    "相邻": "adiacent",
    "不等": "diferit",
    "相同": "identic/acelasi",
    "最大": "maxim",
    "最小": "minim",
    "递增": "crescator",
    "递减": "descrescator",
    "排序": "sortare",
    "倒着": "in ordine inversa",
    "差分": "differential",
    "更新": "actualizare",
    "回答": "raspuns",
    "询问": "intrebare",
    "操作": "operatie",
    "情况": "caz/situatie",
    "条件": "conditie",
    "满足": "satisface",
    "结果": "rezultat",
    "输出": "output/iesire",
    "输入": "input/intrare",
    "数组": "array",
    "字符串": "string",
    "队列": "coada",
    "栈": "stiva",
    "树": "arbore",
    "图": "graf",
    "节点": "nod",
    "子树": "subarbore",
    "根节点": "nod radacina",
    "叶子节点": "nod frunza",
    "左儿子": "fiul stang",
    "右儿子": "fiul drept",
    "父节点": "nod parinte",
    "二分": "cautare binara",
    "贪心": "greedy",
    "动态规划": "programare dinamica",
    "DP": "DP",
    "复杂度": "complexitate",
    "时间复杂度": "complexitate temporala",
    "空间复杂度": "complexitate spatiala",
    "线性": "linear",
    "对数": "logaritmic",
    "平方": "patrat/patratie",
    "指数": "exponential",
    "找到": "gasit",
    "找一个": "gasim",
    "不断": "continuu",
    "循环": "bucla",
    "遍历": "parcurgere",
    "跳过": "sarim",
    "继续": "continuam",
    "退出": "iesim",
    "返回": "returnam",
    "调用": "apelam",
    "函数": "functie",
    "方法": "metoda",
    "参数": "parametru",
    "变量": "variabila",
    "常量": "constanta",
    "初始化": "initializare",
    "清空": "golire/curatare",
    "重置": "resetare",
    "赋值": "atribuire",
    "比较": "comparare",
    "交换": "schimbare/interschimbare",
    "插入": "inserare",
    "删除": "stergere",
    "添加": "adaugare",
    "移除": "eliminare",
    "替换": "inlocuire",
    "反转": "inversare",
    "翻转": "inversare",
    "旋转": "rotare",
    "左旋": "rotare la stanga",
    "右旋": "rotare la dreapta",
    "伸展": "extindere",
    "分裂": "despartire",
    "特别": "special/in special",
    "通常": "de obicei",
    "一般": "in general",
    "每个": "fiecare",
    "所有": "toate",
    "任意": "oricare",
    "某个": "un anumit",
    "第一个": "primul",
    "最后一个": "ultimul",
    "下一个": "urmator",
    "前一个": "anterior/precedent",
    "当前": "curent",
    "原来": "original",
    "新的": "nou",
    "旧的": "vechi",
    "空的": "gol",
    "满的": "plin",
    "有效": "valid",
    "无效": "invalid",
    "正确": "corect",
    "错误": "gresit/incorect",
    "成功": "succes",
    "失败": "esec",
    "开始": "inceput",
    "结束": "sfarsit/final",
    "起点": "punct de start",
    "终点": "punct final/destinatie",
    "边界": "limita/margine",
    "范围": "interval",
    "长度": "lungime",
    "大小": "dimensiune",
    "数量": "numar/cantitate",
    "个数": "numar",
    "总数": "total",
    "总和": "suma totala",
    "平均": "medie",
    "中位数": "mediana",
    "奇数": "impar",
    "偶数": "par",
    "奇偶性": "paritate",
    "同奇偶": "aceeasi paritate",
    "异奇偶": "paritati diferite",
    "互质": "coprim",
    "倍数": "multiplu",
    "因子": "divizor/factor",
    "质数": "prim",
    "合数": "compus",
    "欧拉函数": "functie Euler",
    "最大公约数": "cel mai mare divizor comun",
    "最小公倍数": "cel mai mic multiplu comun",
    "GCD": "GCD",
    "LCM": "LCM",
    "模": "modul/modulo",
    "余数": "rest",
    "取模": "modulo",
    "整除": "divizibil",
    "除法": "impartire",
    "乘法": "inmultire",
    "加法": "adunare",
    "减法": "scadere",
    "异或": "XOR",
    "与": "AND",
    "或": "OR",
    "非": "NOT",
    "位运算": "operatie pe biti",
    "移位": "shiftare",
    "左移": "shift la stanga",
    "右移": "shift la dreapta",
}

def translate_file(filepath):
    """Traduce comentariile dintr-un fisier."""
    try:
        with open(filepath, 'r', encoding='utf-8') as f:
            content = f.read()

        original_content = content
        modified = False

        # Aplica toate traducerile
        for chinese, romanian in translations.items():
            if chinese in content:
                content = content.replace(chinese, romanian)
                modified = True

        # Scrie fisierul doar daca a fost modificat
        if modified:
            with open(filepath, 'w', encoding='utf-8') as f:
                f.write(content)
            print(f"✓ Tradus: {filepath}")
            return True
        return False

    except Exception as e:
        print(f"✗ Eroare la {filepath}: {e}")
        return False

def main():
    """Functia principala."""
    misc_dir = Path("/Users/admin-dev/idei/codeforces-go/misc")

    if not misc_dir.exists():
        print(f"Directorul {misc_dir} nu există!")
        return

    # Gaseste toate fisierele .go
    go_files = list(misc_dir.rglob("*.go"))
    print(f"Găsite {len(go_files)} fișiere Go în {misc_dir}")

    translated_count = 0
    for go_file in go_files:
        if translate_file(go_file):
            translated_count += 1

    print(f"\n✓ Finalizat! {translated_count} fișiere traduse din {len(go_files)}")

if __name__ == "__main__":
    main()
