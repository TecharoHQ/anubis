;; Reference WAT for the fixed HashX test vector, emitted by
;; web/js/lib/hashx-jit.mjs. The runtime emitter produces this straight-line
;; module for each challenge; this file is the readable equivalent and a test
;; vector, not a static module the page loads.
;; cspell:ignore rotr ninstr
;;
(module
  (type (;0;) (func (param i64) (result i64)))
  (type (;1;) (func (result i64)))
  (type (;2;) (func (param i64 i64 i64) (result i64)))
  (type (;3;) (func (result i32)))
  (type (;4;) (func (param i32)))
  (type (;5;) (func (param i32 i32 i32) (result i32)))
  (type (;6;) (func (param i32)))
  (import "anubis" "anubis_update_nonce" (func (;0;) (type 6)))
  (func (;1;) (type 0) (param i64) (result i64)
    (local i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i64 i32)
    i64.const -7999413881309171552
    local.set 13
    i64.const 4205750205684054173
    local.set 14
    i64.const -2044947639791507207
    local.set 15
    i64.const -5012862609427040071
    local.set 16
    local.get 14
    i64.const 238
    i64.xor
    local.set 14
    local.get 16
    local.get 0
    i64.xor
    local.set 16
    local.get 13
    local.get 14
    i64.add
    local.set 13
    local.get 15
    local.get 16
    i64.add
    local.set 15
    local.get 14
    i64.const 13
    i64.rotl
    local.set 14
    local.get 16
    i64.const 16
    i64.rotl
    local.set 16
    local.get 14
    local.get 13
    i64.xor
    local.set 14
    local.get 16
    local.get 15
    i64.xor
    local.set 16
    local.get 13
    i64.const 32
    i64.rotl
    local.set 13
    local.get 15
    local.get 14
    i64.add
    local.set 15
    local.get 13
    local.get 16
    i64.add
    local.set 13
    local.get 14
    i64.const 17
    i64.rotl
    local.set 14
    local.get 16
    i64.const 21
    i64.rotl
    local.set 16
    local.get 14
    local.get 15
    i64.xor
    local.set 14
    local.get 16
    local.get 13
    i64.xor
    local.set 16
    local.get 15
    i64.const 32
    i64.rotl
    local.set 15
    local.get 13
    local.get 14
    i64.add
    local.set 13
    local.get 15
    local.get 16
    i64.add
    local.set 15
    local.get 14
    i64.const 13
    i64.rotl
    local.set 14
    local.get 16
    i64.const 16
    i64.rotl
    local.set 16
    local.get 14
    local.get 13
    i64.xor
    local.set 14
    local.get 16
    local.get 15
    i64.xor
    local.set 16
    local.get 13
    i64.const 32
    i64.rotl
    local.set 13
    local.get 15
    local.get 14
    i64.add
    local.set 15
    local.get 13
    local.get 16
    i64.add
    local.set 13
    local.get 14
    i64.const 17
    i64.rotl
    local.set 14
    local.get 16
    i64.const 21
    i64.rotl
    local.set 16
    local.get 14
    local.get 15
    i64.xor
    local.set 14
    local.get 16
    local.get 13
    i64.xor
    local.set 16
    local.get 15
    i64.const 32
    i64.rotl
    local.set 15
    local.get 13
    local.get 0
    i64.xor
    local.set 13
    local.get 15
    i64.const 238
    i64.xor
    local.set 15
    local.get 13
    local.get 14
    i64.add
    local.set 13
    local.get 15
    local.get 16
    i64.add
    local.set 15
    local.get 14
    i64.const 13
    i64.rotl
    local.set 14
    local.get 16
    i64.const 16
    i64.rotl
    local.set 16
    local.get 14
    local.get 13
    i64.xor
    local.set 14
    local.get 16
    local.get 15
    i64.xor
    local.set 16
    local.get 13
    i64.const 32
    i64.rotl
    local.set 13
    local.get 15
    local.get 14
    i64.add
    local.set 15
    local.get 13
    local.get 16
    i64.add
    local.set 13
    local.get 14
    i64.const 17
    i64.rotl
    local.set 14
    local.get 16
    i64.const 21
    i64.rotl
    local.set 16
    local.get 14
    local.get 15
    i64.xor
    local.set 14
    local.get 16
    local.get 13
    i64.xor
    local.set 16
    local.get 15
    i64.const 32
    i64.rotl
    local.set 15
    local.get 13
    local.get 14
    i64.add
    local.set 13
    local.get 15
    local.get 16
    i64.add
    local.set 15
    local.get 14
    i64.const 13
    i64.rotl
    local.set 14
    local.get 16
    i64.const 16
    i64.rotl
    local.set 16
    local.get 14
    local.get 13
    i64.xor
    local.set 14
    local.get 16
    local.get 15
    i64.xor
    local.set 16
    local.get 13
    i64.const 32
    i64.rotl
    local.set 13
    local.get 15
    local.get 14
    i64.add
    local.set 15
    local.get 13
    local.get 16
    i64.add
    local.set 13
    local.get 14
    i64.const 17
    i64.rotl
    local.set 14
    local.get 16
    i64.const 21
    i64.rotl
    local.set 16
    local.get 14
    local.get 15
    i64.xor
    local.set 14
    local.get 16
    local.get 13
    i64.xor
    local.set 16
    local.get 15
    i64.const 32
    i64.rotl
    local.set 15
    local.get 13
    local.get 14
    i64.add
    local.set 13
    local.get 15
    local.get 16
    i64.add
    local.set 15
    local.get 14
    i64.const 13
    i64.rotl
    local.set 14
    local.get 16
    i64.const 16
    i64.rotl
    local.set 16
    local.get 14
    local.get 13
    i64.xor
    local.set 14
    local.get 16
    local.get 15
    i64.xor
    local.set 16
    local.get 13
    i64.const 32
    i64.rotl
    local.set 13
    local.get 15
    local.get 14
    i64.add
    local.set 15
    local.get 13
    local.get 16
    i64.add
    local.set 13
    local.get 14
    i64.const 17
    i64.rotl
    local.set 14
    local.get 16
    i64.const 21
    i64.rotl
    local.set 16
    local.get 14
    local.get 15
    i64.xor
    local.set 14
    local.get 16
    local.get 13
    i64.xor
    local.set 16
    local.get 15
    i64.const 32
    i64.rotl
    local.set 15
    local.get 13
    local.get 14
    i64.add
    local.set 13
    local.get 15
    local.get 16
    i64.add
    local.set 15
    local.get 14
    i64.const 13
    i64.rotl
    local.set 14
    local.get 16
    i64.const 16
    i64.rotl
    local.set 16
    local.get 14
    local.get 13
    i64.xor
    local.set 14
    local.get 16
    local.get 15
    i64.xor
    local.set 16
    local.get 13
    i64.const 32
    i64.rotl
    local.set 13
    local.get 15
    local.get 14
    i64.add
    local.set 15
    local.get 13
    local.get 16
    i64.add
    local.set 13
    local.get 14
    i64.const 17
    i64.rotl
    local.set 14
    local.get 16
    i64.const 21
    i64.rotl
    local.set 16
    local.get 14
    local.get 15
    i64.xor
    local.set 14
    local.get 16
    local.get 13
    i64.xor
    local.set 16
    local.get 15
    i64.const 32
    i64.rotl
    local.set 15
    local.get 13
    local.set 1
    local.get 14
    local.set 2
    local.get 15
    local.set 3
    local.get 16
    local.set 4
    local.get 14
    i64.const 221
    i64.xor
    local.set 14
    local.get 13
    local.get 14
    i64.add
    local.set 13
    local.get 15
    local.get 16
    i64.add
    local.set 15
    local.get 14
    i64.const 13
    i64.rotl
    local.set 14
    local.get 16
    i64.const 16
    i64.rotl
    local.set 16
    local.get 14
    local.get 13
    i64.xor
    local.set 14
    local.get 16
    local.get 15
    i64.xor
    local.set 16
    local.get 13
    i64.const 32
    i64.rotl
    local.set 13
    local.get 15
    local.get 14
    i64.add
    local.set 15
    local.get 13
    local.get 16
    i64.add
    local.set 13
    local.get 14
    i64.const 17
    i64.rotl
    local.set 14
    local.get 16
    i64.const 21
    i64.rotl
    local.set 16
    local.get 14
    local.get 15
    i64.xor
    local.set 14
    local.get 16
    local.get 13
    i64.xor
    local.set 16
    local.get 15
    i64.const 32
    i64.rotl
    local.set 15
    local.get 13
    local.get 14
    i64.add
    local.set 13
    local.get 15
    local.get 16
    i64.add
    local.set 15
    local.get 14
    i64.const 13
    i64.rotl
    local.set 14
    local.get 16
    i64.const 16
    i64.rotl
    local.set 16
    local.get 14
    local.get 13
    i64.xor
    local.set 14
    local.get 16
    local.get 15
    i64.xor
    local.set 16
    local.get 13
    i64.const 32
    i64.rotl
    local.set 13
    local.get 15
    local.get 14
    i64.add
    local.set 15
    local.get 13
    local.get 16
    i64.add
    local.set 13
    local.get 14
    i64.const 17
    i64.rotl
    local.set 14
    local.get 16
    i64.const 21
    i64.rotl
    local.set 16
    local.get 14
    local.get 15
    i64.xor
    local.set 14
    local.get 16
    local.get 13
    i64.xor
    local.set 16
    local.get 15
    i64.const 32
    i64.rotl
    local.set 15
    local.get 13
    local.get 14
    i64.add
    local.set 13
    local.get 15
    local.get 16
    i64.add
    local.set 15
    local.get 14
    i64.const 13
    i64.rotl
    local.set 14
    local.get 16
    i64.const 16
    i64.rotl
    local.set 16
    local.get 14
    local.get 13
    i64.xor
    local.set 14
    local.get 16
    local.get 15
    i64.xor
    local.set 16
    local.get 13
    i64.const 32
    i64.rotl
    local.set 13
    local.get 15
    local.get 14
    i64.add
    local.set 15
    local.get 13
    local.get 16
    i64.add
    local.set 13
    local.get 14
    i64.const 17
    i64.rotl
    local.set 14
    local.get 16
    i64.const 21
    i64.rotl
    local.set 16
    local.get 14
    local.get 15
    i64.xor
    local.set 14
    local.get 16
    local.get 13
    i64.xor
    local.set 16
    local.get 15
    i64.const 32
    i64.rotl
    local.set 15
    local.get 13
    local.get 14
    i64.add
    local.set 13
    local.get 15
    local.get 16
    i64.add
    local.set 15
    local.get 14
    i64.const 13
    i64.rotl
    local.set 14
    local.get 16
    i64.const 16
    i64.rotl
    local.set 16
    local.get 14
    local.get 13
    i64.xor
    local.set 14
    local.get 16
    local.get 15
    i64.xor
    local.set 16
    local.get 13
    i64.const 32
    i64.rotl
    local.set 13
    local.get 15
    local.get 14
    i64.add
    local.set 15
    local.get 13
    local.get 16
    i64.add
    local.set 13
    local.get 14
    i64.const 17
    i64.rotl
    local.set 14
    local.get 16
    i64.const 21
    i64.rotl
    local.set 16
    local.get 14
    local.get 15
    i64.xor
    local.set 14
    local.get 16
    local.get 13
    i64.xor
    local.set 16
    local.get 15
    i64.const 32
    i64.rotl
    local.set 15
    local.get 13
    local.set 5
    local.get 14
    local.set 6
    local.get 15
    local.set 7
    local.get 16
    local.set 8
    i32.const 1
    local.set 24
    local.get 6
    local.get 2
    i64.mul
    local.set 6
    loop  ;; label = @1
      local.get 2
      local.get 1
      i64.mul
      local.set 2
      local.get 7
      i64.const 27
      i64.rotr
      local.set 7
      local.get 5
      i64.const 1751281595
      i64.xor
      local.set 5
      local.get 8
      local.get 3
      i64.mul
      local.set 8
      local.get 1
      i64.const -1714215636
      i64.xor
      local.set 1
      local.get 4
      local.get 5
      i64.sub
      local.set 4
      local.get 5
      local.get 4
      i64.mul
      local.set 5
      local.get 3
      i64.const 18
      i64.rotr
      local.set 3
      local.get 1
      local.get 4
      i64.xor
      local.set 1
      local.get 2
      i64.const 4294967295
      i64.and
      local.get 1
      i64.const 4294967295
      i64.and
      i64.mul
      local.set 20
      local.get 2
      i64.const 4294967295
      i64.and
      local.get 1
      i64.const 32
      i64.shr_u
      i64.mul
      local.set 21
      local.get 2
      i64.const 32
      i64.shr_u
      local.get 1
      i64.const 4294967295
      i64.and
      i64.mul
      local.set 22
      local.get 2
      i64.const 32
      i64.shr_u
      local.get 1
      i64.const 32
      i64.shr_u
      i64.mul
      local.set 23
      local.get 20
      i64.const 32
      i64.shr_u
      local.get 21
      i64.const 4294967295
      i64.and
      local.get 22
      i64.const 4294967295
      i64.and
      i64.add
      i64.add
      local.set 19
      local.get 23
      local.get 21
      i64.const 32
      i64.shr_u
      local.get 22
      i64.const 32
      i64.shr_u
      i64.add
      local.get 19
      i64.const 32
      i64.shr_u
      i64.add
      i64.add
      local.set 18
      local.get 18
      local.set 2
      local.get 18
      local.set 17
      local.get 6
      i64.const -36521128
      i64.xor
      local.set 6
      local.get 6
      local.get 4
      i64.mul
      local.set 6
      local.get 4
      i64.const -312055849
      i64.add
      local.set 4
      local.get 1
      local.get 7
      i64.sub
      local.set 1
      local.get 4
      local.get 1
      i64.mul
      local.set 4
      local.get 24
      local.get 17
      i64.const 16778260
      i64.and
      i64.const 0
      i64.eq
      i32.and
      if  ;; label = @2
        i32.const 0
        local.set 24
        br 1 (;@1;)
      end
      local.get 3
      local.get 1
      i64.mul
      local.set 3
      local.get 7
      i64.const 1863127121
      i64.add
      local.set 7
      local.get 1
      i64.const -564667649
      i64.xor
      local.set 1
      local.get 8
      i64.const 4294967295
      i64.and
      local.get 8
      i64.const 4294967295
      i64.and
      i64.mul
      local.set 20
      local.get 8
      i64.const 4294967295
      i64.and
      local.get 8
      i64.const 32
      i64.shr_u
      i64.mul
      local.set 21
      local.get 8
      i64.const 32
      i64.shr_u
      local.get 8
      i64.const 4294967295
      i64.and
      i64.mul
      local.set 22
      local.get 8
      i64.const 32
      i64.shr_u
      local.get 8
      i64.const 32
      i64.shr_u
      i64.mul
      local.set 23
      local.get 20
      i64.const 32
      i64.shr_u
      local.get 21
      i64.const 4294967295
      i64.and
      local.get 22
      i64.const 4294967295
      i64.and
      i64.add
      i64.add
      local.set 19
      local.get 23
      local.get 21
      i64.const 32
      i64.shr_u
      local.get 22
      i64.const 32
      i64.shr_u
      i64.add
      local.get 19
      i64.const 32
      i64.shr_u
      i64.add
      i64.add
      local.set 18
      local.get 18
      local.set 8
      local.get 18
      local.set 17
      local.get 5
      i64.const 654495767
      i64.add
      local.set 5
      local.get 2
      local.get 4
      i64.mul
      local.set 2
      local.get 1
      local.get 4
      i64.sub
      local.set 1
      local.get 4
      i64.const -1547910632
      i64.add
      local.set 4
      local.get 4
      local.get 3
      i64.mul
      local.set 4
      local.get 5
      local.get 1
      i64.const 0
      i64.shl
      i64.add
      local.set 5
      local.get 6
      i64.const 1055424290
      i64.add
      local.set 6
      local.get 5
      local.get 1
      i64.mul
      local.set 5
      local.get 3
      local.get 7
      i64.xor
      local.set 3
      local.get 7
      i64.const 59
      i64.rotr
      local.set 7
      local.get 3
      local.get 6
      i64.mul
      local.set 3
      loop  ;; label = @2
        local.get 1
        local.get 7
        i64.mul
        local.set 1
        local.get 2
        local.get 6
        i64.xor
        local.set 2
        local.get 7
        local.get 8
        i64.const 2
        i64.shl
        i64.add
        local.set 7
        local.get 6
        local.get 7
        i64.mul
        local.set 6
        local.get 2
        i64.const -328756127
        i64.add
        local.set 2
        local.get 7
        i64.const 54
        i64.rotr
        local.set 7
        local.get 8
        local.get 2
        i64.mul
        local.set 8
        local.get 2
        local.get 4
        i64.sub
        local.set 2
        local.get 3
        i64.const 198142531
        i64.add
        local.set 3
        local.get 2
        i64.const 4294967295
        i64.and
        local.get 3
        i64.const 4294967295
        i64.and
        i64.mul
        local.set 20
        local.get 2
        i64.const 4294967295
        i64.and
        local.get 3
        i64.const 32
        i64.shr_u
        i64.mul
        local.set 21
        local.get 2
        i64.const 32
        i64.shr_u
        local.get 3
        i64.const 4294967295
        i64.and
        i64.mul
        local.set 22
        local.get 2
        i64.const 32
        i64.shr_u
        local.get 3
        i64.const 32
        i64.shr_u
        i64.mul
        local.set 23
        local.get 20
        i64.const 32
        i64.shr_u
        local.get 21
        i64.const 4294967295
        i64.and
        local.get 22
        i64.const 4294967295
        i64.and
        i64.add
        i64.add
        local.set 19
        local.get 23
        local.get 21
        i64.const 32
        i64.shr_u
        local.get 22
        i64.const 32
        i64.shr_u
        i64.add
        local.get 19
        i64.const 32
        i64.shr_u
        i64.add
        i64.add
        local.set 18
        local.get 18
        local.get 3
        i64.const 0
        local.get 2
        i64.const 0
        i64.lt_s
        select
        i64.sub
        local.set 18
        local.get 18
        local.get 2
        i64.const 0
        local.get 3
        i64.const 0
        i64.lt_s
        select
        i64.sub
        local.set 18
        local.get 18
        local.set 2
        local.get 18
        local.set 17
        local.get 4
        i64.const 59
        i64.rotr
        local.set 4
        local.get 3
        local.get 4
        i64.mul
        local.set 3
        local.get 4
        i64.const -1374585854
        i64.add
        local.set 4
        local.get 7
        i64.const 1463313979
        i64.xor
        local.set 7
        local.get 4
        local.get 1
        i64.mul
        local.set 4
        local.get 24
        local.get 17
        i64.const 2151678978
        i64.and
        i64.const 0
        i64.eq
        i32.and
        if  ;; label = @3
          i32.const 0
          local.set 24
          br 1 (;@2;)
        end
        local.get 5
        local.get 8
        i64.mul
        local.set 5
        local.get 8
        local.get 6
        i64.xor
        local.set 8
        local.get 7
        local.get 6
        i64.sub
        local.set 7
        local.get 2
        i64.const 4294967295
        i64.and
        local.get 8
        i64.const 4294967295
        i64.and
        i64.mul
        local.set 20
        local.get 2
        i64.const 4294967295
        i64.and
        local.get 8
        i64.const 32
        i64.shr_u
        i64.mul
        local.set 21
        local.get 2
        i64.const 32
        i64.shr_u
        local.get 8
        i64.const 4294967295
        i64.and
        i64.mul
        local.set 22
        local.get 2
        i64.const 32
        i64.shr_u
        local.get 8
        i64.const 32
        i64.shr_u
        i64.mul
        local.set 23
        local.get 20
        i64.const 32
        i64.shr_u
        local.get 21
        i64.const 4294967295
        i64.and
        local.get 22
        i64.const 4294967295
        i64.and
        i64.add
        i64.add
        local.set 19
        local.get 23
        local.get 21
        i64.const 32
        i64.shr_u
        local.get 22
        i64.const 32
        i64.shr_u
        i64.add
        local.get 19
        i64.const 32
        i64.shr_u
        i64.add
        i64.add
        local.set 18
        local.get 18
        local.get 8
        i64.const 0
        local.get 2
        i64.const 0
        i64.lt_s
        select
        i64.sub
        local.set 18
        local.get 18
        local.get 2
        i64.const 0
        local.get 8
        i64.const 0
        i64.lt_s
        select
        i64.sub
        local.set 18
        local.get 18
        local.set 2
        local.get 18
        local.set 17
        local.get 3
        local.get 6
        i64.sub
        local.set 3
        local.get 7
        local.get 4
        i64.mul
        local.set 7
        local.get 8
        i64.const -306370596
        i64.add
        local.set 8
        local.get 4
        i64.const 52
        i64.rotr
        local.set 4
        local.get 4
        local.get 3
        i64.mul
        local.set 4
        local.get 8
        i64.const 1912777775
        i64.xor
        local.set 8
        local.get 5
        local.get 6
        i64.xor
        local.set 5
        local.get 5
        local.get 1
        i64.mul
        local.set 5
        local.get 3
        i64.const -906505821
        i64.xor
        local.set 3
        local.get 6
        i64.const 781398143
        i64.add
        local.set 6
        local.get 8
        local.get 1
        i64.mul
        local.set 8
        loop  ;; label = @3
          local.get 6
          local.get 7
          i64.mul
          local.set 6
          local.get 2
          local.get 3
          i64.sub
          local.set 2
          local.get 7
          local.get 4
          i64.xor
          local.set 7
          local.get 7
          local.get 4
          i64.mul
          local.set 7
          local.get 4
          i64.const 21
          i64.rotr
          local.set 4
          local.get 5
          local.get 2
          i64.const 1
          i64.shl
          i64.add
          local.set 5
          local.get 4
          local.get 5
          i64.mul
          local.set 4
          local.get 8
          i64.const 1381856880
          i64.add
          local.set 8
          local.get 5
          i64.const -304911402
          i64.xor
          local.set 5
          local.get 1
          i64.const 4294967295
          i64.and
          local.get 1
          i64.const 4294967295
          i64.and
          i64.mul
          local.set 20
          local.get 1
          i64.const 4294967295
          i64.and
          local.get 1
          i64.const 32
          i64.shr_u
          i64.mul
          local.set 21
          local.get 1
          i64.const 32
          i64.shr_u
          local.get 1
          i64.const 4294967295
          i64.and
          i64.mul
          local.set 22
          local.get 1
          i64.const 32
          i64.shr_u
          local.get 1
          i64.const 32
          i64.shr_u
          i64.mul
          local.set 23
          local.get 20
          i64.const 32
          i64.shr_u
          local.get 21
          i64.const 4294967295
          i64.and
          local.get 22
          i64.const 4294967295
          i64.and
          i64.add
          i64.add
          local.set 19
          local.get 23
          local.get 21
          i64.const 32
          i64.shr_u
          local.get 22
          i64.const 32
          i64.shr_u
          i64.add
          local.get 19
          i64.const 32
          i64.shr_u
          i64.add
          i64.add
          local.set 18
          local.get 18
          local.set 1
          local.get 18
          local.set 17
          local.get 8
          i64.const -1810102347
          i64.xor
          local.set 8
          local.get 8
          local.get 5
          i64.mul
          local.set 8
          local.get 5
          local.get 2
          i64.const 0
          i64.shl
          i64.add
          local.set 5
          local.get 7
          i64.const 1827544843
          i64.xor
          local.set 7
          local.get 5
          local.get 7
          i64.mul
          local.set 5
          local.get 24
          local.get 17
          i64.const 67649538
          i64.and
          i64.const 0
          i64.eq
          i32.and
          if  ;; label = @4
            i32.const 0
            local.set 24
            br 1 (;@3;)
          end
          local.get 3
          local.get 7
          i64.mul
          local.set 3
          local.get 6
          i64.const -17179905
          i64.xor
          local.set 6
          local.get 4
          i64.const -1984312875
          i64.add
          local.set 4
          local.get 6
          i64.const 4294967295
          i64.and
          local.get 6
          i64.const 4294967295
          i64.and
          i64.mul
          local.set 20
          local.get 6
          i64.const 4294967295
          i64.and
          local.get 6
          i64.const 32
          i64.shr_u
          i64.mul
          local.set 21
          local.get 6
          i64.const 32
          i64.shr_u
          local.get 6
          i64.const 4294967295
          i64.and
          i64.mul
          local.set 22
          local.get 6
          i64.const 32
          i64.shr_u
          local.get 6
          i64.const 32
          i64.shr_u
          i64.mul
          local.set 23
          local.get 20
          i64.const 32
          i64.shr_u
          local.get 21
          i64.const 4294967295
          i64.and
          local.get 22
          i64.const 4294967295
          i64.and
          i64.add
          i64.add
          local.set 19
          local.get 23
          local.get 21
          i64.const 32
          i64.shr_u
          local.get 22
          i64.const 32
          i64.shr_u
          i64.add
          local.get 19
          i64.const 32
          i64.shr_u
          i64.add
          i64.add
          local.set 18
          local.get 18
          local.get 6
          i64.const 0
          local.get 6
          i64.const 0
          i64.lt_s
          select
          i64.sub
          local.set 18
          local.get 18
          local.get 6
          i64.const 0
          local.get 6
          i64.const 0
          i64.lt_s
          select
          i64.sub
          local.set 18
          local.get 18
          local.set 6
          local.get 18
          local.set 17
          local.get 8
          i64.const 694074071
          i64.xor
          local.set 8
          local.get 4
          local.get 1
          i64.mul
          local.set 4
          local.get 1
          local.get 2
          i64.xor
          local.set 1
          local.get 2
          i64.const 12617265
          i64.xor
          local.set 2
          local.get 8
          local.get 1
          i64.mul
          local.set 8
          local.get 5
          local.get 3
          i64.const 0
          i64.shl
          i64.add
          local.set 5
          local.get 1
          i64.const 708010653
          i64.xor
          local.set 1
          local.get 5
          local.get 7
          i64.mul
          local.set 5
          local.get 3
          i64.const -938028005
          i64.xor
          local.set 3
          local.get 7
          local.get 2
          i64.sub
          local.set 7
          local.get 7
          local.get 6
          i64.mul
          local.set 7
          loop  ;; label = @4
            local.get 1
            local.get 2
            i64.mul
            local.set 1
            local.get 3
            local.get 6
            i64.xor
            local.set 3
            local.get 4
            i64.const 31
            i64.rotr
            local.set 4
            local.get 4
            local.get 5
            i64.mul
            local.set 4
            local.get 2
            i64.const 38
            i64.rotr
            local.set 2
            local.get 3
            i64.const -1464671338
            i64.xor
            local.set 3
            local.get 6
            local.get 8
            i64.mul
            local.set 6
            local.get 3
            i64.const 1345059628
            i64.add
            local.set 3
            local.get 2
            i64.const 1599253480
            i64.xor
            local.set 2
            local.get 7
            i64.const 4294967295
            i64.and
            local.get 5
            i64.const 4294967295
            i64.and
            i64.mul
            local.set 20
            local.get 7
            i64.const 4294967295
            i64.and
            local.get 5
            i64.const 32
            i64.shr_u
            i64.mul
            local.set 21
            local.get 7
            i64.const 32
            i64.shr_u
            local.get 5
            i64.const 4294967295
            i64.and
            i64.mul
            local.set 22
            local.get 7
            i64.const 32
            i64.shr_u
            local.get 5
            i64.const 32
            i64.shr_u
            i64.mul
            local.set 23
            local.get 20
            i64.const 32
            i64.shr_u
            local.get 21
            i64.const 4294967295
            i64.and
            local.get 22
            i64.const 4294967295
            i64.and
            i64.add
            i64.add
            local.set 19
            local.get 23
            local.get 21
            i64.const 32
            i64.shr_u
            local.get 22
            i64.const 32
            i64.shr_u
            i64.add
            local.get 19
            i64.const 32
            i64.shr_u
            i64.add
            i64.add
            local.set 18
            local.get 18
            local.set 7
            local.get 18
            local.set 17
            local.get 8
            i64.const 32
            i64.rotr
            local.set 8
            local.get 8
            local.get 3
            i64.mul
            local.set 8
            local.get 1
            local.get 2
            i64.sub
            local.set 1
            local.get 5
            i64.const 623074213
            i64.xor
            local.set 5
            local.get 3
            local.get 5
            i64.mul
            local.set 3
            local.get 24
            local.get 17
            i64.const 2621476
            i64.and
            i64.const 0
            i64.eq
            i32.and
            if  ;; label = @5
              i32.const 0
              local.set 24
              br 1 (;@4;)
            end
            local.get 2
            local.get 5
            i64.mul
            local.set 2
            local.get 6
            i64.const -1340903352
            i64.xor
            local.set 6
            local.get 5
            local.get 4
            i64.xor
            local.set 5
            local.get 4
            i64.const 4294967295
            i64.and
            local.get 7
            i64.const 4294967295
            i64.and
            i64.mul
            local.set 20
            local.get 4
            i64.const 4294967295
            i64.and
            local.get 7
            i64.const 32
            i64.shr_u
            i64.mul
            local.set 21
            local.get 4
            i64.const 32
            i64.shr_u
            local.get 7
            i64.const 4294967295
            i64.and
            i64.mul
            local.set 22
            local.get 4
            i64.const 32
            i64.shr_u
            local.get 7
            i64.const 32
            i64.shr_u
            i64.mul
            local.set 23
            local.get 20
            i64.const 32
            i64.shr_u
            local.get 21
            i64.const 4294967295
            i64.and
            local.get 22
            i64.const 4294967295
            i64.and
            i64.add
            i64.add
            local.set 19
            local.get 23
            local.get 21
            i64.const 32
            i64.shr_u
            local.get 22
            i64.const 32
            i64.shr_u
            i64.add
            local.get 19
            i64.const 32
            i64.shr_u
            i64.add
            i64.add
            local.set 18
            local.get 18
            local.set 4
            local.get 18
            local.set 17
            local.get 1
            i64.const 52
            i64.rotr
            local.set 1
            local.get 5
            local.get 1
            i64.mul
            local.set 5
            local.get 3
            i64.const -2012670675
            i64.add
            local.set 3
            local.get 6
            local.get 7
            i64.sub
            local.set 6
            local.get 6
            local.get 1
            i64.mul
            local.set 6
            local.get 2
            i64.const 2093725009
            i64.xor
            local.set 2
            local.get 7
            i64.const 1815557957
            i64.add
            local.set 7
            local.get 3
            local.get 2
            i64.mul
            local.set 3
            local.get 8
            local.get 2
            i64.const 2
            i64.shl
            i64.add
            local.set 8
            local.get 1
            i64.const -1588769019
            i64.xor
            local.set 1
            local.get 2
            local.get 1
            i64.mul
            local.set 2
            loop  ;; label = @5
              local.get 8
              local.get 1
              i64.mul
              local.set 8
              local.get 6
              i64.const 1794000590
              i64.add
              local.set 6
              local.get 7
              i64.const -1832338692
              i64.xor
              local.set 7
              local.get 1
              local.get 6
              i64.mul
              local.set 1
              local.get 4
              i64.const 434259919
              i64.add
              local.set 4
              local.get 6
              local.get 3
              i64.xor
              local.set 6
              local.get 4
              local.get 6
              i64.mul
              local.set 4
              local.get 2
              i64.const -753729727
              i64.xor
              local.set 2
              local.get 3
              local.get 6
              i64.xor
              local.set 3
              local.get 8
              i64.const 4294967295
              i64.and
              local.get 7
              i64.const 4294967295
              i64.and
              i64.mul
              local.set 20
              local.get 8
              i64.const 4294967295
              i64.and
              local.get 7
              i64.const 32
              i64.shr_u
              i64.mul
              local.set 21
              local.get 8
              i64.const 32
              i64.shr_u
              local.get 7
              i64.const 4294967295
              i64.and
              i64.mul
              local.set 22
              local.get 8
              i64.const 32
              i64.shr_u
              local.get 7
              i64.const 32
              i64.shr_u
              i64.mul
              local.set 23
              local.get 20
              i64.const 32
              i64.shr_u
              local.get 21
              i64.const 4294967295
              i64.and
              local.get 22
              i64.const 4294967295
              i64.and
              i64.add
              i64.add
              local.set 19
              local.get 23
              local.get 21
              i64.const 32
              i64.shr_u
              local.get 22
              i64.const 32
              i64.shr_u
              i64.add
              local.get 19
              i64.const 32
              i64.shr_u
              i64.add
              i64.add
              local.set 18
              local.get 18
              local.set 8
              local.get 18
              local.set 17
              local.get 7
              local.get 5
              i64.sub
              local.set 7
              local.get 3
              local.get 2
              i64.mul
              local.set 3
              local.get 2
              local.get 5
              i64.const 0
              i64.shl
              i64.add
              local.set 2
              local.get 6
              i64.const 2062561606
              i64.xor
              local.set 6
              local.get 7
              local.get 4
              i64.mul
              local.set 7
              local.get 24
              local.get 17
              i64.const 16785425
              i64.and
              i64.const 0
              i64.eq
              i32.and
              if  ;; label = @6
                i32.const 0
                local.set 24
                br 1 (;@5;)
              end
              local.get 6
              local.get 2
              i64.mul
              local.set 6
              local.get 1
              i64.const -1693373423
              i64.add
              local.set 1
              local.get 4
              local.get 5
              i64.const 1
              i64.shl
              i64.add
              local.set 4
              local.get 4
              i64.const 4294967295
              i64.and
              local.get 5
              i64.const 4294967295
              i64.and
              i64.mul
              local.set 20
              local.get 4
              i64.const 4294967295
              i64.and
              local.get 5
              i64.const 32
              i64.shr_u
              i64.mul
              local.set 21
              local.get 4
              i64.const 32
              i64.shr_u
              local.get 5
              i64.const 4294967295
              i64.and
              i64.mul
              local.set 22
              local.get 4
              i64.const 32
              i64.shr_u
              local.get 5
              i64.const 32
              i64.shr_u
              i64.mul
              local.set 23
              local.get 20
              i64.const 32
              i64.shr_u
              local.get 21
              i64.const 4294967295
              i64.and
              local.get 22
              i64.const 4294967295
              i64.and
              i64.add
              i64.add
              local.set 19
              local.get 23
              local.get 21
              i64.const 32
              i64.shr_u
              local.get 22
              i64.const 32
              i64.shr_u
              i64.add
              local.get 19
              i64.const 32
              i64.shr_u
              i64.add
              i64.add
              local.set 18
              local.get 18
              local.set 4
              local.get 18
              local.set 17
              local.get 2
              local.get 3
              i64.xor
              local.set 2
              local.get 1
              local.get 8
              i64.mul
              local.set 1
              local.get 2
              i64.const -2021812447
              i64.xor
              local.set 2
              local.get 5
              i64.const 38
              i64.rotr
              local.set 5
              local.get 5
              local.get 8
              i64.mul
              local.set 5
              local.get 7
              local.get 6
              i64.const 3
              i64.shl
              i64.add
              local.set 7
              local.get 3
              i64.const 1602166442
              i64.xor
              local.set 3
              local.get 2
              local.get 7
              i64.mul
              local.set 2
              local.get 6
              i64.const 42
              i64.rotr
              local.set 6
              local.get 3
              local.get 8
              i64.const 3
              i64.shl
              i64.add
              local.set 3
              local.get 3
              local.get 6
              i64.mul
              local.set 3
              loop  ;; label = @6
                local.get 7
                local.get 4
                i64.mul
                local.set 7
                local.get 8
                i64.const -27131721
                i64.xor
                local.set 8
                local.get 1
                i64.const 25
                i64.rotr
                local.set 1
                local.get 6
                local.get 5
                i64.mul
                local.set 6
                local.get 4
                i64.const 1390258803
                i64.add
                local.set 4
                local.get 1
                i64.const 88753033
                i64.xor
                local.set 1
                local.get 8
                local.get 2
                i64.mul
                local.set 8
                local.get 1
                local.get 2
                i64.const 2
                i64.shl
                i64.add
                local.set 1
                local.get 3
                i64.const -1278775587
                i64.add
                local.set 3
                local.get 1
                i64.const 4294967295
                i64.and
                local.get 1
                i64.const 4294967295
                i64.and
                i64.mul
                local.set 20
                local.get 1
                i64.const 4294967295
                i64.and
                local.get 1
                i64.const 32
                i64.shr_u
                i64.mul
                local.set 21
                local.get 1
                i64.const 32
                i64.shr_u
                local.get 1
                i64.const 4294967295
                i64.and
                i64.mul
                local.set 22
                local.get 1
                i64.const 32
                i64.shr_u
                local.get 1
                i64.const 32
                i64.shr_u
                i64.mul
                local.set 23
                local.get 20
                i64.const 32
                i64.shr_u
                local.get 21
                i64.const 4294967295
                i64.and
                local.get 22
                i64.const 4294967295
                i64.and
                i64.add
                i64.add
                local.set 19
                local.get 23
                local.get 21
                i64.const 32
                i64.shr_u
                local.get 22
                i64.const 32
                i64.shr_u
                i64.add
                local.get 19
                i64.const 32
                i64.shr_u
                i64.add
                i64.add
                local.set 18
                local.get 18
                local.set 1
                local.get 18
                local.set 17
                local.get 5
                local.get 7
                i64.xor
                local.set 5
                local.get 4
                local.get 3
                i64.mul
                local.set 4
                local.get 3
                i64.const 1880678822
                i64.xor
                local.set 3
                local.get 7
                i64.const -1364311759
                i64.add
                local.set 7
                local.get 7
                local.get 3
                i64.mul
                local.set 7
                local.get 24
                local.get 17
                i64.const 11535360
                i64.and
                i64.const 0
                i64.eq
                i32.and
                if  ;; label = @7
                  i32.const 0
                  local.set 24
                  br 1 (;@6;)
                end
                local.get 5
                local.get 2
                i64.mul
                local.set 5
                local.get 3
                local.get 2
                i64.const 0
                i64.shl
                i64.add
                local.set 3
                local.get 8
                i64.const -1652916450
                i64.xor
                local.set 8
                local.get 6
                i64.const 4294967295
                i64.and
                local.get 4
                i64.const 4294967295
                i64.and
                i64.mul
                local.set 20
                local.get 6
                i64.const 4294967295
                i64.and
                local.get 4
                i64.const 32
                i64.shr_u
                i64.mul
                local.set 21
                local.get 6
                i64.const 32
                i64.shr_u
                local.get 4
                i64.const 4294967295
                i64.and
                i64.mul
                local.set 22
                local.get 6
                i64.const 32
                i64.shr_u
                local.get 4
                i64.const 32
                i64.shr_u
                i64.mul
                local.set 23
                local.get 20
                i64.const 32
                i64.shr_u
                local.get 21
                i64.const 4294967295
                i64.and
                local.get 22
                i64.const 4294967295
                i64.and
                i64.add
                i64.add
                local.set 19
                local.get 23
                local.get 21
                i64.const 32
                i64.shr_u
                local.get 22
                i64.const 32
                i64.shr_u
                i64.add
                local.get 19
                i64.const 32
                i64.shr_u
                i64.add
                i64.add
                local.set 18
                local.get 18
                local.set 6
                local.get 18
                local.set 17
                local.get 2
                local.get 4
                i64.xor
                local.set 2
                local.get 1
                local.get 4
                i64.mul
                local.set 1
                local.get 4
                local.get 2
                i64.const 3
                i64.shl
                i64.add
                local.set 4
                local.get 2
                i64.const 45
                i64.rotr
                local.set 2
                local.get 3
                local.get 2
                i64.mul
                local.set 3
                local.get 8
                local.get 2
                i64.xor
                local.set 8
                local.get 2
                i64.const 1142891499
                i64.add
                local.set 2
                local.get 4
                local.get 7
                i64.mul
                local.set 4
                local.get 7
                i64.const 14
                i64.rotr
                local.set 7
                local.get 5
                i64.const 778194346
                i64.add
                local.set 5
                local.get 7
                local.get 6
                i64.mul
                local.set 7
                loop  ;; label = @7
                  local.get 2
                  local.get 6
                  i64.mul
                  local.set 2
                  local.get 5
                  local.get 3
                  i64.xor
                  local.set 5
                  local.get 1
                  i64.const 40
                  i64.rotr
                  local.set 1
                  local.get 8
                  local.get 4
                  i64.mul
                  local.set 8
                  local.get 3
                  i64.const -1635318492
                  i64.xor
                  local.set 3
                  local.get 4
                  local.get 6
                  i64.sub
                  local.set 4
                  local.get 3
                  local.get 5
                  i64.mul
                  local.set 3
                  local.get 7
                  i64.const 331690670
                  i64.add
                  local.set 7
                  local.get 4
                  i64.const 25
                  i64.rotr
                  local.set 4
                  local.get 1
                  i64.const 4294967295
                  i64.and
                  local.get 7
                  i64.const 4294967295
                  i64.and
                  i64.mul
                  local.set 20
                  local.get 1
                  i64.const 4294967295
                  i64.and
                  local.get 7
                  i64.const 32
                  i64.shr_u
                  i64.mul
                  local.set 21
                  local.get 1
                  i64.const 32
                  i64.shr_u
                  local.get 7
                  i64.const 4294967295
                  i64.and
                  i64.mul
                  local.set 22
                  local.get 1
                  i64.const 32
                  i64.shr_u
                  local.get 7
                  i64.const 32
                  i64.shr_u
                  i64.mul
                  local.set 23
                  local.get 20
                  i64.const 32
                  i64.shr_u
                  local.get 21
                  i64.const 4294967295
                  i64.and
                  local.get 22
                  i64.const 4294967295
                  i64.and
                  i64.add
                  i64.add
                  local.set 19
                  local.get 23
                  local.get 21
                  i64.const 32
                  i64.shr_u
                  local.get 22
                  i64.const 32
                  i64.shr_u
                  i64.add
                  local.get 19
                  i64.const 32
                  i64.shr_u
                  i64.add
                  i64.add
                  local.set 18
                  local.get 18
                  local.get 7
                  i64.const 0
                  local.get 1
                  i64.const 0
                  i64.lt_s
                  select
                  i64.sub
                  local.set 18
                  local.get 18
                  local.get 1
                  i64.const 0
                  local.get 7
                  i64.const 0
                  i64.lt_s
                  select
                  i64.sub
                  local.set 18
                  local.get 18
                  local.set 1
                  local.get 18
                  local.set 17
                  local.get 6
                  i64.const 2108554763
                  i64.xor
                  local.set 6
                  local.get 4
                  local.get 7
                  i64.mul
                  local.set 4
                  local.get 2
                  i64.const 953685268
                  i64.add
                  local.set 2
                  local.get 8
                  i64.const -398732004
                  i64.xor
                  local.set 8
                  local.get 7
                  local.get 3
                  i64.mul
                  local.set 7
                  local.get 24
                  local.get 17
                  i64.const 2130052
                  i64.and
                  i64.const 0
                  i64.eq
                  i32.and
                  if  ;; label = @8
                    i32.const 0
                    local.set 24
                    br 1 (;@7;)
                  end
                  local.get 2
                  local.get 8
                  i64.mul
                  local.set 2
                  local.get 3
                  i64.const 1164413288
                  i64.xor
                  local.set 3
                  local.get 5
                  i64.const 32
                  i64.rotr
                  local.set 5
                  local.get 8
                  i64.const 4294967295
                  i64.and
                  local.get 8
                  i64.const 4294967295
                  i64.and
                  i64.mul
                  local.set 20
                  local.get 8
                  i64.const 4294967295
                  i64.and
                  local.get 8
                  i64.const 32
                  i64.shr_u
                  i64.mul
                  local.set 21
                  local.get 8
                  i64.const 32
                  i64.shr_u
                  local.get 8
                  i64.const 4294967295
                  i64.and
                  i64.mul
                  local.set 22
                  local.get 8
                  i64.const 32
                  i64.shr_u
                  local.get 8
                  i64.const 32
                  i64.shr_u
                  i64.mul
                  local.set 23
                  local.get 20
                  i64.const 32
                  i64.shr_u
                  local.get 21
                  i64.const 4294967295
                  i64.and
                  local.get 22
                  i64.const 4294967295
                  i64.and
                  i64.add
                  i64.add
                  local.set 19
                  local.get 23
                  local.get 21
                  i64.const 32
                  i64.shr_u
                  local.get 22
                  i64.const 32
                  i64.shr_u
                  i64.add
                  local.get 19
                  i64.const 32
                  i64.shr_u
                  i64.add
                  i64.add
                  local.set 18
                  local.get 18
                  local.set 8
                  local.get 18
                  local.set 17
                  local.get 4
                  i64.const 22
                  i64.rotr
                  local.set 4
                  local.get 1
                  local.get 5
                  i64.mul
                  local.set 1
                  local.get 3
                  i64.const 1036899541
                  i64.add
                  local.set 3
                  local.get 4
                  local.get 5
                  i64.xor
                  local.set 4
                  local.get 3
                  local.get 7
                  i64.mul
                  local.set 3
                  local.get 5
                  i64.const 649860411
                  i64.add
                  local.set 5
                  local.get 4
                  local.get 2
                  i64.const 1
                  i64.shl
                  i64.add
                  local.set 4
                  local.get 4
                  local.get 2
                  i64.mul
                  local.set 4
                  local.get 6
                  local.get 2
                  i64.sub
                  local.set 6
                  local.get 7
                  local.get 2
                  i64.xor
                  local.set 7
                  local.get 6
                  local.get 8
                  i64.mul
                  local.set 6
                  loop  ;; label = @8
                    local.get 5
                    local.get 8
                    i64.mul
                    local.set 5
                    local.get 8
                    i64.const 1285475679
                    i64.xor
                    local.set 8
                    local.get 3
                    i64.const -304121010
                    i64.add
                    local.set 3
                    local.get 8
                    local.get 4
                    i64.mul
                    local.set 8
                    local.get 4
                    i64.const -568804448
                    i64.xor
                    local.set 4
                    local.get 3
                    i64.const 42
                    i64.rotr
                    local.set 3
                    local.get 4
                    local.get 1
                    i64.mul
                    local.set 4
                    local.get 1
                    i64.const 58
                    i64.rotr
                    local.set 1
                    local.get 6
                    local.get 2
                    i64.sub
                    local.set 6
                    local.get 6
                    i64.const 4294967295
                    i64.and
                    local.get 7
                    i64.const 4294967295
                    i64.and
                    i64.mul
                    local.set 20
                    local.get 6
                    i64.const 4294967295
                    i64.and
                    local.get 7
                    i64.const 32
                    i64.shr_u
                    i64.mul
                    local.set 21
                    local.get 6
                    i64.const 32
                    i64.shr_u
                    local.get 7
                    i64.const 4294967295
                    i64.and
                    i64.mul
                    local.set 22
                    local.get 6
                    i64.const 32
                    i64.shr_u
                    local.get 7
                    i64.const 32
                    i64.shr_u
                    i64.mul
                    local.set 23
                    local.get 20
                    i64.const 32
                    i64.shr_u
                    local.get 21
                    i64.const 4294967295
                    i64.and
                    local.get 22
                    i64.const 4294967295
                    i64.and
                    i64.add
                    i64.add
                    local.set 19
                    local.get 23
                    local.get 21
                    i64.const 32
                    i64.shr_u
                    local.get 22
                    i64.const 32
                    i64.shr_u
                    i64.add
                    local.get 19
                    i64.const 32
                    i64.shr_u
                    i64.add
                    i64.add
                    local.set 18
                    local.get 18
                    local.get 7
                    i64.const 0
                    local.get 6
                    i64.const 0
                    i64.lt_s
                    select
                    i64.sub
                    local.set 18
                    local.get 18
                    local.get 6
                    i64.const 0
                    local.get 7
                    i64.const 0
                    i64.lt_s
                    select
                    i64.sub
                    local.set 18
                    local.get 18
                    local.set 6
                    local.get 18
                    local.set 17
                    local.get 7
                    i64.const 1002782550
                    i64.xor
                    local.set 7
                    local.get 7
                    local.get 1
                    i64.mul
                    local.set 7
                    local.get 5
                    i64.const 55
                    i64.rotr
                    local.set 5
                    local.get 8
                    i64.const 1279390843
                    i64.add
                    local.set 8
                    local.get 1
                    local.get 8
                    i64.mul
                    local.set 1
                    local.get 24
                    local.get 17
                    i64.const 527376
                    i64.and
                    i64.const 0
                    i64.eq
                    i32.and
                    if  ;; label = @9
                      i32.const 0
                      local.set 24
                      br 1 (;@8;)
                    end
                    local.get 5
                    local.get 8
                    i64.mul
                    local.set 5
                    local.get 3
                    local.get 8
                    i64.xor
                    local.set 3
                    local.get 8
                    i64.const 59
                    i64.rotr
                    local.set 8
                    local.get 3
                    i64.const 4294967295
                    i64.and
                    local.get 4
                    i64.const 4294967295
                    i64.and
                    i64.mul
                    local.set 20
                    local.get 3
                    i64.const 4294967295
                    i64.and
                    local.get 4
                    i64.const 32
                    i64.shr_u
                    i64.mul
                    local.set 21
                    local.get 3
                    i64.const 32
                    i64.shr_u
                    local.get 4
                    i64.const 4294967295
                    i64.and
                    i64.mul
                    local.set 22
                    local.get 3
                    i64.const 32
                    i64.shr_u
                    local.get 4
                    i64.const 32
                    i64.shr_u
                    i64.mul
                    local.set 23
                    local.get 20
                    i64.const 32
                    i64.shr_u
                    local.get 21
                    i64.const 4294967295
                    i64.and
                    local.get 22
                    i64.const 4294967295
                    i64.and
                    i64.add
                    i64.add
                    local.set 19
                    local.get 23
                    local.get 21
                    i64.const 32
                    i64.shr_u
                    local.get 22
                    i64.const 32
                    i64.shr_u
                    i64.add
                    local.get 19
                    i64.const 32
                    i64.shr_u
                    i64.add
                    i64.add
                    local.set 18
                    local.get 18
                    local.set 3
                    local.get 18
                    local.set 17
                    local.get 2
                    i64.const 52
                    i64.rotr
                    local.set 2
                    local.get 2
                    local.get 6
                    i64.mul
                    local.set 2
                    local.get 1
                    local.get 7
                    i64.sub
                    local.set 1
                    local.get 6
                    local.get 8
                    i64.xor
                    local.set 6
                    local.get 1
                    local.get 6
                    i64.mul
                    local.set 1
                    local.get 8
                    i64.const 1325995331
                    i64.xor
                    local.set 8
                    local.get 4
                    i64.const 198806093
                    i64.add
                    local.set 4
                    local.get 4
                    local.get 5
                    i64.mul
                    local.set 4
                    local.get 6
                    local.get 7
                    i64.sub
                    local.set 6
                    local.get 7
                    i64.const -1490263451
                    i64.add
                    local.set 7
                    local.get 6
                    local.get 7
                    i64.mul
                    local.set 6
                    loop  ;; label = @9
                      local.get 3
                      local.get 2
                      i64.mul
                      local.set 3
                      local.get 1
                      i64.const 1109859257
                      i64.xor
                      local.set 1
                      local.get 5
                      local.get 2
                      i64.xor
                      local.set 5
                      local.get 1
                      local.get 7
                      i64.mul
                      local.set 1
                      local.get 4
                      i64.const -130111284
                      i64.xor
                      local.set 4
                      local.get 8
                      i64.const -760423492
                      i64.add
                      local.set 8
                      local.get 8
                      local.get 7
                      i64.mul
                      local.set 8
                      local.get 7
                      local.get 5
                      i64.xor
                      local.set 7
                      local.get 6
                      i64.const -783681378
                      i64.add
                      local.set 6
                      local.get 6
                      i64.const 4294967295
                      i64.and
                      local.get 4
                      i64.const 4294967295
                      i64.and
                      i64.mul
                      local.set 20
                      local.get 6
                      i64.const 4294967295
                      i64.and
                      local.get 4
                      i64.const 32
                      i64.shr_u
                      i64.mul
                      local.set 21
                      local.get 6
                      i64.const 32
                      i64.shr_u
                      local.get 4
                      i64.const 4294967295
                      i64.and
                      i64.mul
                      local.set 22
                      local.get 6
                      i64.const 32
                      i64.shr_u
                      local.get 4
                      i64.const 32
                      i64.shr_u
                      i64.mul
                      local.set 23
                      local.get 20
                      i64.const 32
                      i64.shr_u
                      local.get 21
                      i64.const 4294967295
                      i64.and
                      local.get 22
                      i64.const 4294967295
                      i64.and
                      i64.add
                      i64.add
                      local.set 19
                      local.get 23
                      local.get 21
                      i64.const 32
                      i64.shr_u
                      local.get 22
                      i64.const 32
                      i64.shr_u
                      i64.add
                      local.get 19
                      i64.const 32
                      i64.shr_u
                      i64.add
                      i64.add
                      local.set 18
                      local.get 18
                      local.get 4
                      i64.const 0
                      local.get 6
                      i64.const 0
                      i64.lt_s
                      select
                      i64.sub
                      local.set 18
                      local.get 18
                      local.get 6
                      i64.const 0
                      local.get 4
                      i64.const 0
                      i64.lt_s
                      select
                      i64.sub
                      local.set 18
                      local.get 18
                      local.set 6
                      local.get 18
                      local.set 17
                      local.get 3
                      i64.const 2091798250
                      i64.xor
                      local.set 3
                      local.get 4
                      local.get 2
                      i64.mul
                      local.set 4
                      local.get 3
                      local.get 2
                      i64.xor
                      local.set 3
                      local.get 2
                      i64.const -501016892
                      i64.add
                      local.set 2
                      local.get 5
                      local.get 1
                      i64.mul
                      local.set 5
                      local.get 24
                      local.get 17
                      i64.const 135267392
                      i64.and
                      i64.const 0
                      i64.eq
                      i32.and
                      if  ;; label = @10
                        i32.const 0
                        local.set 24
                        br 1 (;@9;)
                      end
                      local.get 3
                      local.get 7
                      i64.mul
                      local.set 3
                      local.get 2
                      i64.const 12
                      i64.rotr
                      local.set 2
                      local.get 8
                      local.get 7
                      i64.xor
                      local.set 8
                      local.get 7
                      i64.const 4294967295
                      i64.and
                      local.get 7
                      i64.const 4294967295
                      i64.and
                      i64.mul
                      local.set 20
                      local.get 7
                      i64.const 4294967295
                      i64.and
                      local.get 7
                      i64.const 32
                      i64.shr_u
                      i64.mul
                      local.set 21
                      local.get 7
                      i64.const 32
                      i64.shr_u
                      local.get 7
                      i64.const 4294967295
                      i64.and
                      i64.mul
                      local.set 22
                      local.get 7
                      i64.const 32
                      i64.shr_u
                      local.get 7
                      i64.const 32
                      i64.shr_u
                      i64.mul
                      local.set 23
                      local.get 20
                      i64.const 32
                      i64.shr_u
                      local.get 21
                      i64.const 4294967295
                      i64.and
                      local.get 22
                      i64.const 4294967295
                      i64.and
                      i64.add
                      i64.add
                      local.set 19
                      local.get 23
                      local.get 21
                      i64.const 32
                      i64.shr_u
                      local.get 22
                      i64.const 32
                      i64.shr_u
                      i64.add
                      local.get 19
                      i64.const 32
                      i64.shr_u
                      i64.add
                      i64.add
                      local.set 18
                      local.get 18
                      local.set 7
                      local.get 18
                      local.set 17
                      local.get 6
                      i64.const 54
                      i64.rotr
                      local.set 6
                      local.get 2
                      local.get 8
                      i64.mul
                      local.set 2
                      local.get 8
                      i64.const 1783681061
                      i64.add
                      local.set 8
                      local.get 4
                      local.get 5
                      i64.const 0
                      i64.shl
                      i64.add
                      local.set 4
                      local.get 4
                      local.get 6
                      i64.mul
                      local.set 4
                      local.get 8
                      i64.const 48
                      i64.rotr
                      local.set 8
                      local.get 5
                      local.get 3
                      i64.const 1
                      i64.shl
                      i64.add
                      local.set 5
                      local.get 6
                      local.get 8
                      i64.mul
                      local.set 6
                      local.get 8
                      i64.const 1436636998
                      i64.xor
                      local.set 8
                      local.get 1
                      local.get 5
                      i64.xor
                      local.set 1
                      local.get 1
                      local.get 8
                      i64.mul
                      local.set 1
                      loop  ;; label = @10
                        local.get 8
                        local.get 2
                        i64.mul
                        local.set 8
                        local.get 7
                        i64.const 50
                        i64.rotr
                        local.set 7
                        local.get 3
                        i64.const 1016205335
                        i64.xor
                        local.set 3
                        local.get 3
                        local.get 5
                        i64.mul
                        local.set 3
                        local.get 2
                        local.get 6
                        i64.xor
                        local.set 2
                        local.get 7
                        local.get 6
                        i64.sub
                        local.set 7
                        local.get 2
                        local.get 1
                        i64.mul
                        local.set 2
                        local.get 4
                        i64.const -506683694
                        i64.add
                        local.set 4
                        local.get 6
                        i64.const 61
                        i64.rotr
                        local.set 6
                        local.get 1
                        i64.const 4294967295
                        i64.and
                        local.get 7
                        i64.const 4294967295
                        i64.and
                        i64.mul
                        local.set 20
                        local.get 1
                        i64.const 4294967295
                        i64.and
                        local.get 7
                        i64.const 32
                        i64.shr_u
                        i64.mul
                        local.set 21
                        local.get 1
                        i64.const 32
                        i64.shr_u
                        local.get 7
                        i64.const 4294967295
                        i64.and
                        i64.mul
                        local.set 22
                        local.get 1
                        i64.const 32
                        i64.shr_u
                        local.get 7
                        i64.const 32
                        i64.shr_u
                        i64.mul
                        local.set 23
                        local.get 20
                        i64.const 32
                        i64.shr_u
                        local.get 21
                        i64.const 4294967295
                        i64.and
                        local.get 22
                        i64.const 4294967295
                        i64.and
                        i64.add
                        i64.add
                        local.set 19
                        local.get 23
                        local.get 21
                        i64.const 32
                        i64.shr_u
                        local.get 22
                        i64.const 32
                        i64.shr_u
                        i64.add
                        local.get 19
                        i64.const 32
                        i64.shr_u
                        i64.add
                        i64.add
                        local.set 18
                        local.get 18
                        local.get 7
                        i64.const 0
                        local.get 1
                        i64.const 0
                        i64.lt_s
                        select
                        i64.sub
                        local.set 18
                        local.get 18
                        local.get 1
                        i64.const 0
                        local.get 7
                        i64.const 0
                        i64.lt_s
                        select
                        i64.sub
                        local.set 18
                        local.get 18
                        local.set 1
                        local.get 18
                        local.set 17
                        local.get 7
                        i64.const 1831088369
                        i64.xor
                        local.set 7
                        local.get 6
                        local.get 8
                        i64.mul
                        local.set 6
                        local.get 4
                        local.get 7
                        i64.sub
                        local.set 4
                        local.get 5
                        i64.const -961580141
                        i64.xor
                        local.set 5
                        local.get 5
                        local.get 8
                        i64.mul
                        local.set 5
                        local.get 24
                        local.get 17
                        i64.const 34305
                        i64.and
                        i64.const 0
                        i64.eq
                        i32.and
                        if  ;; label = @11
                          i32.const 0
                          local.set 24
                          br 1 (;@10;)
                        end
                        local.get 4
                        local.get 3
                        i64.mul
                        local.set 4
                        local.get 7
                        i64.const -1093411802
                        i64.add
                        local.set 7
                        local.get 3
                        local.get 2
                        i64.const 1
                        i64.shl
                        i64.add
                        local.set 3
                        local.get 8
                        i64.const 4294967295
                        i64.and
                        local.get 2
                        i64.const 4294967295
                        i64.and
                        i64.mul
                        local.set 20
                        local.get 8
                        i64.const 4294967295
                        i64.and
                        local.get 2
                        i64.const 32
                        i64.shr_u
                        i64.mul
                        local.set 21
                        local.get 8
                        i64.const 32
                        i64.shr_u
                        local.get 2
                        i64.const 4294967295
                        i64.and
                        i64.mul
                        local.set 22
                        local.get 8
                        i64.const 32
                        i64.shr_u
                        local.get 2
                        i64.const 32
                        i64.shr_u
                        i64.mul
                        local.set 23
                        local.get 20
                        i64.const 32
                        i64.shr_u
                        local.get 21
                        i64.const 4294967295
                        i64.and
                        local.get 22
                        i64.const 4294967295
                        i64.and
                        i64.add
                        i64.add
                        local.set 19
                        local.get 23
                        local.get 21
                        i64.const 32
                        i64.shr_u
                        local.get 22
                        i64.const 32
                        i64.shr_u
                        i64.add
                        local.get 19
                        i64.const 32
                        i64.shr_u
                        i64.add
                        i64.add
                        local.set 18
                        local.get 18
                        local.set 8
                        local.get 18
                        local.set 17
                        local.get 2
                        i64.const 1916757387
                        i64.add
                        local.set 2
                        local.get 2
                        local.get 1
                        i64.mul
                        local.set 2
                        local.get 7
                        i64.const -1049027143
                        i64.xor
                        local.set 7
                        local.get 1
                        i64.const 1685547031
                        i64.add
                        local.set 1
                        local.get 3
                        local.get 1
                        i64.mul
                        local.set 3
                        local.get 4
                        i64.const -946142059
                        i64.add
                        local.set 4
                        local.get 5
                        i64.const 25
                        i64.rotr
                        local.set 5
                        local.get 7
                        local.get 5
                        i64.mul
                        local.set 7
                        local.get 5
                        i64.const -2026739698
                        i64.add
                        local.set 5
                        local.get 4
                        local.get 6
                        i64.sub
                        local.set 4
                        local.get 1
                        local.get 4
                        i64.mul
                        local.set 1
                        loop  ;; label = @11
                          local.get 5
                          local.get 3
                          i64.mul
                          local.set 5
                          local.get 3
                          i64.const -1897479550
                          i64.add
                          local.set 3
                          local.get 6
                          i64.const 1033256197
                          i64.xor
                          local.set 6
                          local.get 6
                          local.get 4
                          i64.mul
                          local.set 6
                          local.get 2
                          local.get 3
                          i64.xor
                          local.set 2
                          local.get 7
                          i64.const -58904156
                          i64.add
                          local.set 7
                          local.get 8
                          local.get 3
                          i64.mul
                          local.set 8
                          local.get 3
                          i64.const 366434199
                          i64.xor
                          local.set 3
                          local.get 2
                          local.get 4
                          i64.xor
                          local.set 2
                          local.get 3
                          i64.const 4294967295
                          i64.and
                          local.get 1
                          i64.const 4294967295
                          i64.and
                          i64.mul
                          local.set 20
                          local.get 3
                          i64.const 4294967295
                          i64.and
                          local.get 1
                          i64.const 32
                          i64.shr_u
                          i64.mul
                          local.set 21
                          local.get 3
                          i64.const 32
                          i64.shr_u
                          local.get 1
                          i64.const 4294967295
                          i64.and
                          i64.mul
                          local.set 22
                          local.get 3
                          i64.const 32
                          i64.shr_u
                          local.get 1
                          i64.const 32
                          i64.shr_u
                          i64.mul
                          local.set 23
                          local.get 20
                          i64.const 32
                          i64.shr_u
                          local.get 21
                          i64.const 4294967295
                          i64.and
                          local.get 22
                          i64.const 4294967295
                          i64.and
                          i64.add
                          i64.add
                          local.set 19
                          local.get 23
                          local.get 21
                          i64.const 32
                          i64.shr_u
                          local.get 22
                          i64.const 32
                          i64.shr_u
                          i64.add
                          local.get 19
                          i64.const 32
                          i64.shr_u
                          i64.add
                          i64.add
                          local.set 18
                          local.get 18
                          local.set 3
                          local.get 18
                          local.set 17
                          local.get 1
                          i64.const 57697221
                          i64.xor
                          local.set 1
                          local.get 4
                          local.get 6
                          i64.mul
                          local.set 4
                          local.get 6
                          i64.const -2039051597
                          i64.xor
                          local.set 6
                          local.get 1
                          i64.const 1808917894
                          i64.add
                          local.set 1
                          local.get 2
                          local.get 7
                          i64.mul
                          local.set 2
                          local.get 24
                          local.get 17
                          i64.const 1090523648
                          i64.and
                          i64.const 0
                          i64.eq
                          i32.and
                          if  ;; label = @12
                            i32.const 0
                            local.set 24
                            br 1 (;@11;)
                          end
                          local.get 6
                          local.get 8
                          i64.mul
                          local.set 6
                          local.get 7
                          i64.const -89720194
                          i64.xor
                          local.set 7
                          local.get 5
                          local.get 8
                          i64.const 2
                          i64.shl
                          i64.add
                          local.set 5
                          local.get 7
                          i64.const 4294967295
                          i64.and
                          local.get 4
                          i64.const 4294967295
                          i64.and
                          i64.mul
                          local.set 20
                          local.get 7
                          i64.const 4294967295
                          i64.and
                          local.get 4
                          i64.const 32
                          i64.shr_u
                          i64.mul
                          local.set 21
                          local.get 7
                          i64.const 32
                          i64.shr_u
                          local.get 4
                          i64.const 4294967295
                          i64.and
                          i64.mul
                          local.set 22
                          local.get 7
                          i64.const 32
                          i64.shr_u
                          local.get 4
                          i64.const 32
                          i64.shr_u
                          i64.mul
                          local.set 23
                          local.get 20
                          i64.const 32
                          i64.shr_u
                          local.get 21
                          i64.const 4294967295
                          i64.and
                          local.get 22
                          i64.const 4294967295
                          i64.and
                          i64.add
                          i64.add
                          local.set 19
                          local.get 23
                          local.get 21
                          i64.const 32
                          i64.shr_u
                          local.get 22
                          i64.const 32
                          i64.shr_u
                          i64.add
                          local.get 19
                          i64.const 32
                          i64.shr_u
                          i64.add
                          i64.add
                          local.set 18
                          local.get 18
                          local.get 4
                          i64.const 0
                          local.get 7
                          i64.const 0
                          i64.lt_s
                          select
                          i64.sub
                          local.set 18
                          local.get 18
                          local.get 7
                          i64.const 0
                          local.get 4
                          i64.const 0
                          i64.lt_s
                          select
                          i64.sub
                          local.set 18
                          local.get 18
                          local.set 7
                          local.get 18
                          local.set 17
                          local.get 1
                          local.get 5
                          i64.sub
                          local.set 1
                          local.get 3
                          local.get 1
                          i64.mul
                          local.set 3
                          local.get 1
                          local.get 8
                          i64.sub
                          local.set 1
                          local.get 4
                          local.get 8
                          i64.xor
                          local.set 4
                          local.get 5
                          local.get 4
                          i64.mul
                          local.set 5
                          local.get 6
                          local.get 8
                          i64.sub
                          local.set 6
                          local.get 4
                          i64.const -1706747804
                          i64.xor
                          local.set 4
                          local.get 6
                          local.get 4
                          i64.mul
                          local.set 6
                          local.get 1
                          i64.const 1823987005
                          i64.add
                          local.set 1
                          local.get 2
                          local.get 4
                          i64.xor
                          local.set 2
                          local.get 2
                          local.get 4
                          i64.mul
                          local.set 2
                          loop  ;; label = @12
                            local.get 4
                            local.get 7
                            i64.mul
                            local.set 4
                            local.get 7
                            i64.const 561566489
                            i64.add
                            local.set 7
                            local.get 1
                            i64.const 42
                            i64.rotr
                            local.set 1
                            local.get 7
                            local.get 5
                            i64.mul
                            local.set 7
                            local.get 1
                            local.get 3
                            i64.const 3
                            i64.shl
                            i64.add
                            local.set 1
                            local.get 6
                            i64.const 1419414701
                            i64.add
                            local.set 6
                            local.get 6
                            local.get 8
                            i64.mul
                            local.set 6
                            local.get 5
                            local.get 2
                            i64.sub
                            local.set 5
                            local.get 3
                            local.get 8
                            i64.xor
                            local.set 3
                            local.get 5
                            i64.const 4294967295
                            i64.and
                            local.get 5
                            i64.const 4294967295
                            i64.and
                            i64.mul
                            local.set 20
                            local.get 5
                            i64.const 4294967295
                            i64.and
                            local.get 5
                            i64.const 32
                            i64.shr_u
                            i64.mul
                            local.set 21
                            local.get 5
                            i64.const 32
                            i64.shr_u
                            local.get 5
                            i64.const 4294967295
                            i64.and
                            i64.mul
                            local.set 22
                            local.get 5
                            i64.const 32
                            i64.shr_u
                            local.get 5
                            i64.const 32
                            i64.shr_u
                            i64.mul
                            local.set 23
                            local.get 20
                            i64.const 32
                            i64.shr_u
                            local.get 21
                            i64.const 4294967295
                            i64.and
                            local.get 22
                            i64.const 4294967295
                            i64.and
                            i64.add
                            i64.add
                            local.set 19
                            local.get 23
                            local.get 21
                            i64.const 32
                            i64.shr_u
                            local.get 22
                            i64.const 32
                            i64.shr_u
                            i64.add
                            local.get 19
                            i64.const 32
                            i64.shr_u
                            i64.add
                            i64.add
                            local.set 18
                            local.get 18
                            local.set 5
                            local.get 18
                            local.set 17
                            local.get 2
                            i64.const 627496709
                            i64.xor
                            local.set 2
                            local.get 2
                            local.get 8
                            i64.mul
                            local.set 2
                            local.get 7
                            i64.const 32
                            i64.rotr
                            local.set 7
                            local.get 8
                            i64.const -363475737
                            i64.xor
                            local.set 8
                            local.get 3
                            local.get 4
                            i64.mul
                            local.set 3
                            local.get 24
                            local.get 17
                            i64.const 2147525632
                            i64.and
                            i64.const 0
                            i64.eq
                            i32.and
                            if  ;; label = @13
                              i32.const 0
                              local.set 24
                              br 1 (;@12;)
                            end
                            local.get 1
                            local.get 7
                            i64.mul
                            local.set 1
                            local.get 6
                            i64.const 44
                            i64.rotr
                            local.set 6
                            local.get 8
                            local.get 4
                            i64.const 0
                            i64.shl
                            i64.add
                            local.set 8
                            local.get 2
                            i64.const 4294967295
                            i64.and
                            local.get 5
                            i64.const 4294967295
                            i64.and
                            i64.mul
                            local.set 20
                            local.get 2
                            i64.const 4294967295
                            i64.and
                            local.get 5
                            i64.const 32
                            i64.shr_u
                            i64.mul
                            local.set 21
                            local.get 2
                            i64.const 32
                            i64.shr_u
                            local.get 5
                            i64.const 4294967295
                            i64.and
                            i64.mul
                            local.set 22
                            local.get 2
                            i64.const 32
                            i64.shr_u
                            local.get 5
                            i64.const 32
                            i64.shr_u
                            i64.mul
                            local.set 23
                            local.get 20
                            i64.const 32
                            i64.shr_u
                            local.get 21
                            i64.const 4294967295
                            i64.and
                            local.get 22
                            i64.const 4294967295
                            i64.and
                            i64.add
                            i64.add
                            local.set 19
                            local.get 23
                            local.get 21
                            i64.const 32
                            i64.shr_u
                            local.get 22
                            i64.const 32
                            i64.shr_u
                            i64.add
                            local.get 19
                            i64.const 32
                            i64.shr_u
                            i64.add
                            i64.add
                            local.set 18
                            local.get 18
                            local.set 2
                            local.get 18
                            local.set 17
                            local.get 7
                            local.get 6
                            i64.xor
                            local.set 7
                            local.get 8
                            local.get 3
                            i64.mul
                            local.set 8
                            local.get 5
                            i64.const -1624121023
                            i64.xor
                            local.set 5
                            local.get 4
                            i64.const -847355682
                            i64.add
                            local.set 4
                            local.get 7
                            local.get 3
                            i64.mul
                            local.set 7
                            local.get 4
                            i64.const -1655778907
                            i64.xor
                            local.set 4
                            local.get 6
                            local.get 1
                            i64.xor
                            local.set 6
                            local.get 5
                            local.get 1
                            i64.mul
                            local.set 5
                            local.get 4
                            local.get 1
                            i64.sub
                            local.set 4
                            local.get 3
                            i64.const 15
                            i64.rotr
                            local.set 3
                            local.get 3
                            local.get 2
                            i64.mul
                            local.set 3
                            loop  ;; label = @13
                              local.get 6
                              local.get 2
                              i64.mul
                              local.set 6
                              local.get 7
                              local.get 1
                              i64.xor
                              local.set 7
                              local.get 8
                              i64.const 91672888
                              i64.xor
                              local.set 8
                              local.get 8
                              local.get 2
                              i64.mul
                              local.set 8
                              local.get 5
                              i64.const 11
                              i64.rotr
                              local.set 5
                              local.get 2
                              local.get 4
                              i64.sub
                              local.set 2
                              local.get 5
                              local.get 1
                              i64.mul
                              local.set 5
                              local.get 1
                              local.get 2
                              i64.sub
                              local.set 1
                              local.get 7
                              i64.const 2101762942
                              i64.add
                              local.set 7
                              local.get 7
                              i64.const 4294967295
                              i64.and
                              local.get 2
                              i64.const 4294967295
                              i64.and
                              i64.mul
                              local.set 20
                              local.get 7
                              i64.const 4294967295
                              i64.and
                              local.get 2
                              i64.const 32
                              i64.shr_u
                              i64.mul
                              local.set 21
                              local.get 7
                              i64.const 32
                              i64.shr_u
                              local.get 2
                              i64.const 4294967295
                              i64.and
                              i64.mul
                              local.set 22
                              local.get 7
                              i64.const 32
                              i64.shr_u
                              local.get 2
                              i64.const 32
                              i64.shr_u
                              i64.mul
                              local.set 23
                              local.get 20
                              i64.const 32
                              i64.shr_u
                              local.get 21
                              i64.const 4294967295
                              i64.and
                              local.get 22
                              i64.const 4294967295
                              i64.and
                              i64.add
                              i64.add
                              local.set 19
                              local.get 23
                              local.get 21
                              i64.const 32
                              i64.shr_u
                              local.get 22
                              i64.const 32
                              i64.shr_u
                              i64.add
                              local.get 19
                              i64.const 32
                              i64.shr_u
                              i64.add
                              i64.add
                              local.set 18
                              local.get 18
                              local.get 2
                              i64.const 0
                              local.get 7
                              i64.const 0
                              i64.lt_s
                              select
                              i64.sub
                              local.set 18
                              local.get 18
                              local.get 7
                              i64.const 0
                              local.get 2
                              i64.const 0
                              i64.lt_s
                              select
                              i64.sub
                              local.set 18
                              local.get 18
                              local.set 7
                              local.get 18
                              local.set 17
                              local.get 3
                              local.get 6
                              i64.const 0
                              i64.shl
                              i64.add
                              local.set 3
                              local.get 3
                              local.get 8
                              i64.mul
                              local.set 3
                              local.get 8
                              i64.const 43
                              i64.rotr
                              local.set 8
                              local.get 6
                              i64.const 311595550
                              i64.xor
                              local.set 6
                              local.get 2
                              local.get 8
                              i64.mul
                              local.set 2
                              local.get 24
                              local.get 17
                              i64.const 557842464
                              i64.and
                              i64.const 0
                              i64.eq
                              i32.and
                              if  ;; label = @14
                                i32.const 0
                                local.set 24
                                br 1 (;@13;)
                              end
                              local.get 6
                              local.get 1
                              i64.mul
                              local.set 6
                              local.get 1
                              local.get 5
                              i64.sub
                              local.set 1
                              local.get 4
                              i64.const 50
                              i64.rotr
                              local.set 4
                              local.get 3
                              i64.const 4294967295
                              i64.and
                              local.get 7
                              i64.const 4294967295
                              i64.and
                              i64.mul
                              local.set 20
                              local.get 3
                              i64.const 4294967295
                              i64.and
                              local.get 7
                              i64.const 32
                              i64.shr_u
                              i64.mul
                              local.set 21
                              local.get 3
                              i64.const 32
                              i64.shr_u
                              local.get 7
                              i64.const 4294967295
                              i64.and
                              i64.mul
                              local.set 22
                              local.get 3
                              i64.const 32
                              i64.shr_u
                              local.get 7
                              i64.const 32
                              i64.shr_u
                              i64.mul
                              local.set 23
                              local.get 20
                              i64.const 32
                              i64.shr_u
                              local.get 21
                              i64.const 4294967295
                              i64.and
                              local.get 22
                              i64.const 4294967295
                              i64.and
                              i64.add
                              i64.add
                              local.set 19
                              local.get 23
                              local.get 21
                              i64.const 32
                              i64.shr_u
                              local.get 22
                              i64.const 32
                              i64.shr_u
                              i64.add
                              local.get 19
                              i64.const 32
                              i64.shr_u
                              i64.add
                              i64.add
                              local.set 18
                              local.get 18
                              local.get 7
                              i64.const 0
                              local.get 3
                              i64.const 0
                              i64.lt_s
                              select
                              i64.sub
                              local.set 18
                              local.get 18
                              local.get 3
                              i64.const 0
                              local.get 7
                              i64.const 0
                              i64.lt_s
                              select
                              i64.sub
                              local.set 18
                              local.get 18
                              local.set 3
                              local.get 18
                              local.set 17
                              local.get 7
                              local.get 8
                              i64.xor
                              local.set 7
                              local.get 4
                              local.get 8
                              i64.mul
                              local.set 4
                              local.get 1
                              local.get 5
                              i64.xor
                              local.set 1
                              local.get 8
                              local.get 7
                              i64.const 0
                              i64.shl
                              i64.add
                              local.set 8
                              local.get 1
                              local.get 8
                              i64.mul
                              local.set 1
                              local.get 2
                              i64.const 42
                              i64.rotr
                              local.set 2
                              local.get 7
                              i64.const 2139884708
                              i64.xor
                              local.set 7
                              local.get 7
                              local.get 8
                              i64.mul
                              local.set 7
                              local.get 5
                              i64.const -372323171
                              i64.xor
                              local.set 5
                              local.get 8
                              local.get 2
                              i64.sub
                              local.set 8
                              local.get 2
                              local.get 5
                              i64.mul
                              local.set 2
                              loop  ;; label = @14
                                local.get 3
                                local.get 1
                                i64.mul
                                local.set 3
                                local.get 6
                                i64.const 19
                                i64.rotr
                                local.set 6
                                local.get 8
                                local.get 4
                                i64.xor
                                local.set 8
                                local.get 6
                                local.get 4
                                i64.mul
                                local.set 6
                                local.get 7
                                i64.const 2
                                i64.rotr
                                local.set 7
                                local.get 1
                                i64.const -1869002465
                                i64.add
                                local.set 1
                                local.get 5
                                local.get 1
                                i64.mul
                                local.set 5
                                local.get 2
                                local.get 8
                                i64.xor
                                local.set 2
                                local.get 4
                                local.get 8
                                i64.const 0
                                i64.shl
                                i64.add
                                local.set 4
                                local.get 1
                                i64.const 4294967295
                                i64.and
                                local.get 4
                                i64.const 4294967295
                                i64.and
                                i64.mul
                                local.set 20
                                local.get 1
                                i64.const 4294967295
                                i64.and
                                local.get 4
                                i64.const 32
                                i64.shr_u
                                i64.mul
                                local.set 21
                                local.get 1
                                i64.const 32
                                i64.shr_u
                                local.get 4
                                i64.const 4294967295
                                i64.and
                                i64.mul
                                local.set 22
                                local.get 1
                                i64.const 32
                                i64.shr_u
                                local.get 4
                                i64.const 32
                                i64.shr_u
                                i64.mul
                                local.set 23
                                local.get 20
                                i64.const 32
                                i64.shr_u
                                local.get 21
                                i64.const 4294967295
                                i64.and
                                local.get 22
                                i64.const 4294967295
                                i64.and
                                i64.add
                                i64.add
                                local.set 19
                                local.get 23
                                local.get 21
                                i64.const 32
                                i64.shr_u
                                local.get 22
                                i64.const 32
                                i64.shr_u
                                i64.add
                                local.get 19
                                i64.const 32
                                i64.shr_u
                                i64.add
                                i64.add
                                local.set 18
                                local.get 18
                                local.get 4
                                i64.const 0
                                local.get 1
                                i64.const 0
                                i64.lt_s
                                select
                                i64.sub
                                local.set 18
                                local.get 18
                                local.get 1
                                i64.const 0
                                local.get 4
                                i64.const 0
                                i64.lt_s
                                select
                                i64.sub
                                local.set 18
                                local.get 18
                                local.set 1
                                local.get 18
                                local.set 17
                                local.get 7
                                i64.const 721437781
                                i64.add
                                local.set 7
                                local.get 4
                                local.get 6
                                i64.mul
                                local.set 4
                                local.get 2
                                i64.const -1757467830
                                i64.xor
                                local.set 2
                                local.get 3
                                i64.const -129728333
                                i64.add
                                local.set 3
                                local.get 2
                                local.get 3
                                i64.mul
                                local.set 2
                                local.get 24
                                local.get 17
                                i64.const 1208500224
                                i64.and
                                i64.const 0
                                i64.eq
                                i32.and
                                if  ;; label = @15
                                  i32.const 0
                                  local.set 24
                                  br 1 (;@14;)
                                end
                                local.get 7
                                local.get 8
                                i64.mul
                                local.set 7
                                local.get 8
                                local.get 5
                                i64.xor
                                local.set 8
                                local.get 3
                                i64.const 1273423040
                                i64.xor
                                local.set 3
                                local.get 1
                                i64.const 4294967295
                                i64.and
                                local.get 3
                                i64.const 4294967295
                                i64.and
                                i64.mul
                                local.set 20
                                local.get 1
                                i64.const 4294967295
                                i64.and
                                local.get 3
                                i64.const 32
                                i64.shr_u
                                i64.mul
                                local.set 21
                                local.get 1
                                i64.const 32
                                i64.shr_u
                                local.get 3
                                i64.const 4294967295
                                i64.and
                                i64.mul
                                local.set 22
                                local.get 1
                                i64.const 32
                                i64.shr_u
                                local.get 3
                                i64.const 32
                                i64.shr_u
                                i64.mul
                                local.set 23
                                local.get 20
                                i64.const 32
                                i64.shr_u
                                local.get 21
                                i64.const 4294967295
                                i64.and
                                local.get 22
                                i64.const 4294967295
                                i64.and
                                i64.add
                                i64.add
                                local.set 19
                                local.get 23
                                local.get 21
                                i64.const 32
                                i64.shr_u
                                local.get 22
                                i64.const 32
                                i64.shr_u
                                i64.add
                                local.get 19
                                i64.const 32
                                i64.shr_u
                                i64.add
                                i64.add
                                local.set 18
                                local.get 18
                                local.set 1
                                local.get 18
                                local.set 17
                                local.get 8
                                i64.const 1754457201
                                i64.xor
                                local.set 8
                                local.get 8
                                local.get 5
                                i64.mul
                                local.set 8
                                local.get 6
                                i64.const 6
                                i64.rotr
                                local.set 6
                                local.get 3
                                i64.const -517134154
                                i64.add
                                local.set 3
                                local.get 3
                                local.get 7
                                i64.mul
                                local.set 3
                                local.get 5
                                local.get 2
                                i64.const 2
                                i64.shl
                                i64.add
                                local.set 5
                                local.get 7
                                i64.const 1131692258
                                i64.xor
                                local.set 7
                                local.get 7
                                local.get 2
                                i64.mul
                                local.set 7
                                local.get 2
                                i64.const 63
                                i64.rotr
                                local.set 2
                                local.get 5
                                i64.const 1060553126
                                i64.add
                                local.set 5
                                local.get 5
                                local.get 4
                                i64.mul
                                local.set 5
                                loop  ;; label = @15
                                  local.get 1
                                  local.get 6
                                  i64.mul
                                  local.set 1
                                  local.get 2
                                  local.get 4
                                  i64.xor
                                  local.set 2
                                  local.get 6
                                  i64.const -1943640794
                                  i64.add
                                  local.set 6
                                  local.get 2
                                  local.get 3
                                  i64.mul
                                  local.set 2
                                  local.get 7
                                  i64.const 47
                                  i64.rotr
                                  local.set 7
                                  local.get 6
                                  local.get 4
                                  i64.xor
                                  local.set 6
                                  local.get 6
                                  local.get 4
                                  i64.mul
                                  local.set 6
                                  local.get 7
                                  i64.const -1972709457
                                  i64.xor
                                  local.set 7
                                  local.get 3
                                  i64.const 50
                                  i64.rotr
                                  local.set 3
                                  local.get 7
                                  i64.const 4294967295
                                  i64.and
                                  local.get 1
                                  i64.const 4294967295
                                  i64.and
                                  i64.mul
                                  local.set 20
                                  local.get 7
                                  i64.const 4294967295
                                  i64.and
                                  local.get 1
                                  i64.const 32
                                  i64.shr_u
                                  i64.mul
                                  local.set 21
                                  local.get 7
                                  i64.const 32
                                  i64.shr_u
                                  local.get 1
                                  i64.const 4294967295
                                  i64.and
                                  i64.mul
                                  local.set 22
                                  local.get 7
                                  i64.const 32
                                  i64.shr_u
                                  local.get 1
                                  i64.const 32
                                  i64.shr_u
                                  i64.mul
                                  local.set 23
                                  local.get 20
                                  i64.const 32
                                  i64.shr_u
                                  local.get 21
                                  i64.const 4294967295
                                  i64.and
                                  local.get 22
                                  i64.const 4294967295
                                  i64.and
                                  i64.add
                                  i64.add
                                  local.set 19
                                  local.get 23
                                  local.get 21
                                  i64.const 32
                                  i64.shr_u
                                  local.get 22
                                  i64.const 32
                                  i64.shr_u
                                  i64.add
                                  local.get 19
                                  i64.const 32
                                  i64.shr_u
                                  i64.add
                                  i64.add
                                  local.set 18
                                  local.get 18
                                  local.get 1
                                  i64.const 0
                                  local.get 7
                                  i64.const 0
                                  i64.lt_s
                                  select
                                  i64.sub
                                  local.set 18
                                  local.get 18
                                  local.get 7
                                  i64.const 0
                                  local.get 1
                                  i64.const 0
                                  i64.lt_s
                                  select
                                  i64.sub
                                  local.set 18
                                  local.get 18
                                  local.set 7
                                  local.get 18
                                  local.set 17
                                  local.get 3
                                  local.get 1
                                  i64.const 3
                                  i64.shl
                                  i64.add
                                  local.set 3
                                  local.get 3
                                  local.get 2
                                  i64.mul
                                  local.set 3
                                  local.get 2
                                  local.get 4
                                  i64.const 0
                                  i64.shl
                                  i64.add
                                  local.set 2
                                  local.get 1
                                  i64.const 134332268
                                  i64.add
                                  local.set 1
                                  local.get 1
                                  local.get 5
                                  i64.mul
                                  local.set 1
                                  local.get 24
                                  local.get 17
                                  i64.const 14400
                                  i64.and
                                  i64.const 0
                                  i64.eq
                                  i32.and
                                  if  ;; label = @16
                                    i32.const 0
                                    local.set 24
                                    br 1 (;@15;)
                                  end
                                  local.get 2
                                  local.get 4
                                  i64.mul
                                  local.set 2
                                  local.get 6
                                  i64.const 1573162616
                                  i64.xor
                                  local.set 6
                                  local.get 8
                                  i64.const 1002244245
                                  i64.add
                                  local.set 8
                                  local.get 3
                                  i64.const 4294967295
                                  i64.and
                                  local.get 3
                                  i64.const 4294967295
                                  i64.and
                                  i64.mul
                                  local.set 20
                                  local.get 3
                                  i64.const 4294967295
                                  i64.and
                                  local.get 3
                                  i64.const 32
                                  i64.shr_u
                                  i64.mul
                                  local.set 21
                                  local.get 3
                                  i64.const 32
                                  i64.shr_u
                                  local.get 3
                                  i64.const 4294967295
                                  i64.and
                                  i64.mul
                                  local.set 22
                                  local.get 3
                                  i64.const 32
                                  i64.shr_u
                                  local.get 3
                                  i64.const 32
                                  i64.shr_u
                                  i64.mul
                                  local.set 23
                                  local.get 20
                                  i64.const 32
                                  i64.shr_u
                                  local.get 21
                                  i64.const 4294967295
                                  i64.and
                                  local.get 22
                                  i64.const 4294967295
                                  i64.and
                                  i64.add
                                  i64.add
                                  local.set 19
                                  local.get 23
                                  local.get 21
                                  i64.const 32
                                  i64.shr_u
                                  local.get 22
                                  i64.const 32
                                  i64.shr_u
                                  i64.add
                                  local.get 19
                                  i64.const 32
                                  i64.shr_u
                                  i64.add
                                  i64.add
                                  local.set 18
                                  local.get 18
                                  local.set 3
                                  local.get 18
                                  local.set 17
                                  local.get 8
                                  local.get 4
                                  i64.const 0
                                  i64.shl
                                  i64.add
                                  local.set 8
                                  local.get 6
                                  local.get 1
                                  i64.mul
                                  local.set 6
                                  local.get 7
                                  local.get 8
                                  i64.const 1
                                  i64.shl
                                  i64.add
                                  local.set 7
                                  local.get 8
                                  i64.const -1265585627
                                  i64.add
                                  local.set 8
                                  local.get 7
                                  local.get 8
                                  i64.mul
                                  local.set 7
                                  local.get 1
                                  local.get 8
                                  i64.sub
                                  local.set 1
                                  local.get 2
                                  i64.const 43
                                  i64.rotr
                                  local.set 2
                                  local.get 2
                                  local.get 4
                                  i64.mul
                                  local.set 2
                                  local.get 5
                                  i64.const 2116295967
                                  i64.add
                                  local.set 5
                                  local.get 8
                                  i64.const 62
                                  i64.rotr
                                  local.set 8
                                  local.get 8
                                  local.get 1
                                  i64.mul
                                  local.set 8
                                  loop  ;; label = @16
                                    local.get 5
                                    local.get 1
                                    i64.mul
                                    local.set 5
                                    local.get 6
                                    local.get 1
                                    i64.sub
                                    local.set 6
                                    local.get 4
                                    local.get 1
                                    i64.xor
                                    local.set 4
                                    local.get 6
                                    local.get 2
                                    i64.mul
                                    local.set 6
                                    local.get 2
                                    i64.const -543508782
                                    i64.add
                                    local.set 2
                                    local.get 3
                                    i64.const 1121353118
                                    i64.xor
                                    local.set 3
                                    local.get 3
                                    local.get 4
                                    i64.mul
                                    local.set 3
                                    local.get 7
                                    i64.const -300849249
                                    i64.add
                                    local.set 7
                                    local.get 8
                                    i64.const 8
                                    i64.rotr
                                    local.set 8
                                    local.get 4
                                    i64.const 4294967295
                                    i64.and
                                    local.get 7
                                    i64.const 4294967295
                                    i64.and
                                    i64.mul
                                    local.set 20
                                    local.get 4
                                    i64.const 4294967295
                                    i64.and
                                    local.get 7
                                    i64.const 32
                                    i64.shr_u
                                    i64.mul
                                    local.set 21
                                    local.get 4
                                    i64.const 32
                                    i64.shr_u
                                    local.get 7
                                    i64.const 4294967295
                                    i64.and
                                    i64.mul
                                    local.set 22
                                    local.get 4
                                    i64.const 32
                                    i64.shr_u
                                    local.get 7
                                    i64.const 32
                                    i64.shr_u
                                    i64.mul
                                    local.set 23
                                    local.get 20
                                    i64.const 32
                                    i64.shr_u
                                    local.get 21
                                    i64.const 4294967295
                                    i64.and
                                    local.get 22
                                    i64.const 4294967295
                                    i64.and
                                    i64.add
                                    i64.add
                                    local.set 19
                                    local.get 23
                                    local.get 21
                                    i64.const 32
                                    i64.shr_u
                                    local.get 22
                                    i64.const 32
                                    i64.shr_u
                                    i64.add
                                    local.get 19
                                    i64.const 32
                                    i64.shr_u
                                    i64.add
                                    i64.add
                                    local.set 18
                                    local.get 18
                                    local.set 4
                                    local.get 18
                                    local.set 17
                                    local.get 8
                                    local.get 7
                                    i64.xor
                                    local.set 8
                                    local.get 8
                                    local.get 2
                                    i64.mul
                                    local.set 8
                                    local.get 6
                                    local.get 5
                                    i64.sub
                                    local.set 6
                                    local.get 1
                                    local.get 5
                                    i64.xor
                                    local.set 1
                                    local.get 2
                                    local.get 1
                                    i64.mul
                                    local.set 2
                                    local.get 24
                                    local.get 17
                                    i64.const 8536096
                                    i64.and
                                    i64.const 0
                                    i64.eq
                                    i32.and
                                    if  ;; label = @17
                                      i32.const 0
                                      local.set 24
                                      br 1 (;@16;)
                                    end
                                    local.get 1
                                    local.get 7
                                    i64.mul
                                    local.set 1
                                    local.get 5
                                    i64.const 2096667212
                                    i64.add
                                    local.set 5
                                    local.get 3
                                    local.get 7
                                    i64.const 3
                                    i64.shl
                                    i64.add
                                    local.set 3
                                    local.get 4
                                    i64.const 4294967295
                                    i64.and
                                    local.get 5
                                    i64.const 4294967295
                                    i64.and
                                    i64.mul
                                    local.set 20
                                    local.get 4
                                    i64.const 4294967295
                                    i64.and
                                    local.get 5
                                    i64.const 32
                                    i64.shr_u
                                    i64.mul
                                    local.set 21
                                    local.get 4
                                    i64.const 32
                                    i64.shr_u
                                    local.get 5
                                    i64.const 4294967295
                                    i64.and
                                    i64.mul
                                    local.set 22
                                    local.get 4
                                    i64.const 32
                                    i64.shr_u
                                    local.get 5
                                    i64.const 32
                                    i64.shr_u
                                    i64.mul
                                    local.set 23
                                    local.get 20
                                    i64.const 32
                                    i64.shr_u
                                    local.get 21
                                    i64.const 4294967295
                                    i64.and
                                    local.get 22
                                    i64.const 4294967295
                                    i64.and
                                    i64.add
                                    i64.add
                                    local.set 19
                                    local.get 23
                                    local.get 21
                                    i64.const 32
                                    i64.shr_u
                                    local.get 22
                                    i64.const 32
                                    i64.shr_u
                                    i64.add
                                    local.get 19
                                    i64.const 32
                                    i64.shr_u
                                    i64.add
                                    i64.add
                                    local.set 18
                                    local.get 18
                                    local.get 5
                                    i64.const 0
                                    local.get 4
                                    i64.const 0
                                    i64.lt_s
                                    select
                                    i64.sub
                                    local.set 18
                                    local.get 18
                                    local.get 4
                                    i64.const 0
                                    local.get 5
                                    i64.const 0
                                    i64.lt_s
                                    select
                                    i64.sub
                                    local.set 18
                                    local.get 18
                                    local.set 4
                                    local.get 18
                                    local.set 17
                                    local.get 6
                                    i64.const -2113618318
                                    i64.add
                                    local.set 6
                                    local.get 6
                                    local.get 3
                                    i64.mul
                                    local.set 6
                                    local.get 2
                                    local.get 5
                                    i64.sub
                                    local.set 2
                                    local.get 8
                                    i64.const -1214094993
                                    i64.xor
                                    local.set 8
                                    local.get 8
                                    local.get 3
                                    i64.mul
                                    local.set 8
                                    local.get 1
                                    i64.const 1484597256
                                    i64.add
                                    local.set 1
                                    local.get 5
                                    local.get 2
                                    i64.const 0
                                    i64.shl
                                    i64.add
                                    local.set 5
                                    local.get 1
                                    local.get 5
                                    i64.mul
                                    local.set 1
                                    local.get 5
                                    local.get 7
                                    i64.sub
                                    local.set 5
                                    local.get 2
                                    i64.const -1027141669
                                    i64.add
                                    local.set 2
                                  end
                                end
                              end
                            end
                          end
                        end
                      end
                    end
                  end
                end
              end
            end
          end
        end
      end
    end
    local.get 1
    i64.const -7999413881309171552
    i64.add
    local.set 1
    local.get 2
    i64.const 4205750205684054173
    i64.add
    local.set 2
    local.get 7
    i64.const -2044947639791507207
    i64.add
    local.set 7
    local.get 8
    i64.const -5012862609427040071
    i64.add
    local.set 8
    local.get 1
    local.get 2
    i64.add
    local.set 1
    local.get 3
    local.get 4
    i64.add
    local.set 3
    local.get 2
    i64.const 13
    i64.rotl
    local.set 2
    local.get 4
    i64.const 16
    i64.rotl
    local.set 4
    local.get 2
    local.get 1
    i64.xor
    local.set 2
    local.get 4
    local.get 3
    i64.xor
    local.set 4
    local.get 1
    i64.const 32
    i64.rotl
    local.set 1
    local.get 3
    local.get 2
    i64.add
    local.set 3
    local.get 1
    local.get 4
    i64.add
    local.set 1
    local.get 2
    i64.const 17
    i64.rotl
    local.set 2
    local.get 4
    i64.const 21
    i64.rotl
    local.set 4
    local.get 2
    local.get 3
    i64.xor
    local.set 2
    local.get 4
    local.get 1
    i64.xor
    local.set 4
    local.get 3
    i64.const 32
    i64.rotl
    local.set 3
    local.get 5
    local.get 6
    i64.add
    local.set 5
    local.get 7
    local.get 8
    i64.add
    local.set 7
    local.get 6
    i64.const 13
    i64.rotl
    local.set 6
    local.get 8
    i64.const 16
    i64.rotl
    local.set 8
    local.get 6
    local.get 5
    i64.xor
    local.set 6
    local.get 8
    local.get 7
    i64.xor
    local.set 8
    local.get 5
    i64.const 32
    i64.rotl
    local.set 5
    local.get 7
    local.get 6
    i64.add
    local.set 7
    local.get 5
    local.get 8
    i64.add
    local.set 5
    local.get 6
    i64.const 17
    i64.rotl
    local.set 6
    local.get 8
    i64.const 21
    i64.rotl
    local.set 8
    local.get 6
    local.get 7
    i64.xor
    local.set 6
    local.get 8
    local.get 5
    i64.xor
    local.set 8
    local.get 7
    i64.const 32
    i64.rotl
    local.set 7
    i32.const 0
    local.get 1
    local.get 5
    i64.xor
    i64.store
    i32.const 0
    local.get 2
    local.get 6
    i64.xor
    i64.store offset=8
    i32.const 0
    local.get 3
    local.get 7
    i64.xor
    i64.store offset=16
    i32.const 0
    local.get 4
    local.get 8
    i64.xor
    i64.store offset=24
    call 2)
  (func (;2;) (type 1) (result i64)
    (local i32 i64 i32)
    i32.const 0
    local.set 0
    i64.const 0
    local.set 1
    block  ;; label = @1
      loop  ;; label = @2
        local.get 0
        i32.const 32
        i32.ge_u
        br_if 1 (;@1;)
        local.get 0
        i32.load8_u
        local.set 2
        local.get 2
        i32.eqz
        if  ;; label = @3
          local.get 1
          i64.const 8
          i64.add
          local.set 1
        else
          local.get 1
          local.get 2
          i32.clz
          i32.const 24
          i32.sub
          i64.extend_i32_u
          i64.add
          local.set 1
          br 2 (;@1;)
        end
        local.get 0
        i32.const 1
        i32.add
        local.set 0
        br 0 (;@2;)
      end
    end
    local.get 1)
  (func (;3;) (type 2) (param i64 i64 i64) (result i64)
    (local i64 i64 i64)
    local.get 0
    local.set 3
    local.get 0
    local.get 2
    i64.add
    local.set 4
    block  ;; label = @1
      loop  ;; label = @2
        local.get 3
        local.get 4
        i64.ge_s
        br_if 1 (;@1;)
        local.get 3
        call 1
        local.set 5
        local.get 5
        local.get 1
        i64.ge_s
        if  ;; label = @3
          local.get 3
          return
        end
        local.get 3
        i64.const 1
        i64.add
        local.set 3
        br 0 (;@2;)
      end
    end
    i64.const -1)
  (func (;4;) (type 3) (result i32)
    i32.const 512)
  (func (;5;) (type 3) (result i32)
    i32.const 64)
  (func (;6;) (type 4) (param i32))
  (func (;7;) (type 3) (result i32)
    i32.const 0)
  (func (;8;) (type 3) (result i32)
    i32.const 32)
  (func (;9;) (type 5) (param i32 i32 i32) (result i32)
    (local i32 i32 i32 i64)
    local.get 2
    i32.eqz
    if  ;; label = @1
      i32.const 1
      local.set 4
    else
      local.get 2
      local.set 4
    end
    local.get 1
    local.set 3
    loop  ;; label = @1
      local.get 3
      i64.extend_i32_u
      call 1
      local.set 6
      local.get 6
      local.get 0
      i64.extend_i32_u
      i64.ge_s
      if  ;; label = @2
        local.get 3
        return
      end
      local.get 3
      local.set 5
      local.get 3
      local.get 4
      i32.add
      local.set 3
      local.get 3
      i32.const 10
      i32.shr_u
      local.get 5
      i32.const 10
      i32.shr_u
      i32.ne
      if  ;; label = @2
        local.get 3
        call 0
      end
      br 0 (;@1;)
    end
    unreachable)
  (memory (;0;) 1)
  (export "memory" (memory 0))
  (export "hash" (func 1))
  (export "digest" (func 1))
  (export "solve" (func 3))
  (export "ninstr" (func 4))
  (export "data_ptr" (func 5))
  (export "set_data_length" (func 6))
  (export "result_hash_ptr" (func 7))
  (export "result_hash_size" (func 8))
  (export "anubis_work" (func 9)))
