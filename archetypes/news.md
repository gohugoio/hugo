---
title: {{ replace .File.ContentBaseName "-" " " | strings.FirstUpper }}
description:
publishDate: {{ .Date }}
---
