// layout.cpp checks at compile time the offsets of mecab_node_t that
// node.go reads.
#include <stddef.h>
#include "mecab.h"

#define AT(field, offset) \
  static_assert(offsetof(mecab_node_t, field) == offset, #field)

AT(prev, 0);
AT(next, 4);
AT(enext, 8);
AT(bnext, 12);
AT(surface, 24);
AT(feature, 28);
AT(id, 32);
AT(length, 36);
AT(rlength, 38);
AT(rcAttr, 40);
AT(lcAttr, 42);
AT(posid, 44);
AT(char_type, 46);
AT(stat, 47);
AT(isbest, 48);
AT(alpha, 52);
AT(beta, 56);
AT(prob, 60);
AT(wcost, 64);
AT(cost, 68);
