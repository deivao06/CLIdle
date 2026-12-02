# Roadmap

O que falta no CLIdle, em ordem sugerida. Decisões de design ficam em [`design.md`](design.md); detalhes de cada versão publicada estão nas releases do GitHub.

## Próximos

1. **Variedade de monstros no fundo (R11 da auditoria).** Há 10 tipos; a partir do andar ~24 o dragão jovem é o último e a dificuldade vem só de números maiores. Tipos novos com comportamento novo (morto-vivo, velocidade, sono, lentidão já existem como alavancas). Ver `balance-audit/06-recommendations.md` → R11.
2. **Itens lendários únicos.** Lendários com nome e efeito próprios, em vez de só raridade.
3. **Outras variações de andar.** Além de calabouço e caverna.
4. **Materiais.** Recurso novo vindo da dungeon, para prédios ou ferreiro.

## Feito

Exploração, combate, loot e retirada, cidade e save, chefes, atalhos e progresso offline; classes, atributos e habilidades; táticas (gambits); versão web e PWA; playground; dungeons de 100 andares, cavernas e prestígio; portas; Guilda de Aventureiros com heróis em paralelo e prédios; tela da guilda com mini-mapas e registro com hora.

## Descartado

Não retomar sem pedido do dono:

- Grupo de heróis na mesma expedição.
- Magias por loot (livros e pergaminhos).
- Poção de mana.
- Portas trancadas e quebrar porta.
- Auditoria: R6 (FOR proporcional à arma), R8 (penalidade de morte), R9 (crítico no `incoming()`), R10 (defesa dos monstros abaixo do HP).
