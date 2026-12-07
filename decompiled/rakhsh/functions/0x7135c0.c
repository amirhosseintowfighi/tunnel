// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.NewIdentity
// address: 0x7135c0
// body: available
// range: 0x7135c0-0x713d04 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a63938 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/config.go:56
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.NewIdentity() ??? */

undefined1  [64] pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_NewIdentity(void)

{
  byte bVar1;
  undefined8 extraout_RAX;
  undefined8 extraout_RAX_00;
  undefined8 extraout_RAX_01;
  string (*pasVar2) [1];
  crypto_x509_ExtKeyUsage (*pacVar3) [2];
  uint8 *ptr;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RCX_01;
  int iVar8;
  uint uVar9;
  undefined8 extraout_RBX;
  undefined8 extraout_RBX_00;
  undefined8 extraout_RBX_01;
  int iVar10;
  int extraout_RBX_02;
  undefined1 *unaff_RBP;
  undefined1 *puVar11;
  undefined8 *puVar12;
  undefined1 auVar4 [64];
  undefined1 auVar5 [64];
  undefined1 auVar6 [64];
  undefined1 auVar7 [64];
  byte bVar13;
  char *pcVar14;
  undefined8 uVar15;
  crypto_elliptic_Curve c;
  io_Reader rand;
  io_Reader rand_00;
  any key;
  string sVar16;
  multireturn_crypto_ecdsa_PrivateKey___error_ mVar17;
  multireturn_math_big_Int___error_ mVar18;
  time_Time tVar19;
  __byte _Var20;
  __uint8 _Var21;
  multireturn___byte_error_ mVar22;
  io_Reader r;
  any priv;
  any pub;
  
  pcVar14 = (char *)0x0;
  uVar15 = 0;
  bVar13 = 0;
  do {
    puVar11 = unaff_RBP;
    if (CURRENT_G.stackguard0 < (undefined1 *)((int)register0x00000020 + -0x6f0)) {
      puVar11 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(char **)((int)register0x00000020 + -0x6a8) = pcVar14;
      *(undefined8 *)((int)register0x00000020 + -0x6a0) = uVar15;
      *(char **)((int)register0x00000020 + -0x698) = pcVar14;
      *(undefined8 *)((int)register0x00000020 + -0x690) = uVar15;
      *(char **)((int)register0x00000020 + -0x688) = pcVar14;
      *(undefined8 *)((int)register0x00000020 + -0x680) = uVar15;
      if (DAT_00b56ad0 == 0) {
        *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713611;
        sync::sync___Once__doSlow
                  ((sync_Once *)&DAT_00b56ad0,(func__ *)&PTR_crypto_elliptic_initAll_00838630);
      }
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713632;
      c.data = PTR_PTR_00b25398;
      c.tab = (crypto_elliptic_Curve_itab *)
              &crypto/elliptic::
               _crypto_elliptic_nistCurve__crypto_internal_fips140_nistec_P256Point___implements__elliptic_Curve__itab
      ;
      r.data = DAT_00b34468;
      r.tab = DAT_00b34460;
      mVar17 = crypto/ecdsa::crypto_ecdsa_GenerateKey(c,r);
      if (mVar17.~r1.tab != (error_itab *)0x0) {
        *(char **)((int)register0x00000020 + -0x6a8) = pcVar14;
        *(undefined8 *)((int)register0x00000020 + -0x6a0) = uVar15;
        *(char **)((int)register0x00000020 + -0x698) = pcVar14;
        *(undefined8 *)((int)register0x00000020 + -0x690) = uVar15;
        *(char **)((int)register0x00000020 + -0x688) = pcVar14;
        *(undefined8 *)((int)register0x00000020 + -0x680) = uVar15;
        auVar7._8_8_ = 0;
        auVar7._0_8_ = *(uint *)((int)register0x00000020 + -0x6a8);
        auVar7._16_8_ = *(undefined8 *)((int)register0x00000020 + -0x698);
        auVar7._24_8_ = 0;
        auVar7._32_8_ = *(undefined8 *)((int)register0x00000020 + -0x688);
        auVar7._40_8_ = 0;
        auVar7._48_8_ = mVar17.~r1.tab;
        auVar7._56_8_ = mVar17.~r1.data;
        return auVar7;
      }
      *(crypto_ecdsa_PrivateKey **)((int)register0x00000020 + -0x668) = mVar17.~r0;
      *(undefined1 *)((int)register0x00000020 + -0x48) = 0;
      *(undefined8 *)((int)register0x00000020 + -0x40) = 0;
      *(char **)((int)register0x00000020 + -0x38) = pcVar14;
      *(undefined8 *)((int)register0x00000020 + -0x30) = uVar15;
      *(undefined8 *)((int)register0x00000020 + -0x6e8) = 1;
      *(undefined1 *)((int)register0x00000020 + -0x68) = 0;
      *(undefined8 *)((int)register0x00000020 + -0x58) = 1;
      *(undefined8 *)((int)register0x00000020 + -0x50) = 1;
      *(undefined1 **)((int)register0x00000020 + -0x60) =
           (undefined1 *)((int)register0x00000020 + -0x6e8);
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x7136c7;
      math/big::math_big_nat_lsh(*(math_big_nat *)((int)register0x00000020 + -0x40));
      *(undefined8 *)((int)register0x00000020 + -0x38) = extraout_RBX;
      *(undefined8 *)((int)register0x00000020 + -0x30) = extraout_RCX;
      *(undefined8 *)((int)register0x00000020 + -0x40) = extraout_RAX;
      *(undefined1 *)((int)register0x00000020 + -0x48) =
           *(undefined1 *)((int)register0x00000020 + -0x68);
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713709;
      rand.data = DAT_00b34468;
      rand.tab = DAT_00b34460;
      mVar18 = crypto/rand::crypto_rand_Int(rand,(math_big_Int *)((int)register0x00000020 + -0x48));
      if (mVar18.~r1.tab != (error_itab *)0x0) {
        *(char **)((int)register0x00000020 + -0x6a8) = pcVar14;
        *(undefined8 *)((int)register0x00000020 + -0x6a0) = uVar15;
        *(char **)((int)register0x00000020 + -0x698) = pcVar14;
        *(undefined8 *)((int)register0x00000020 + -0x690) = uVar15;
        *(char **)((int)register0x00000020 + -0x688) = pcVar14;
        *(undefined8 *)((int)register0x00000020 + -0x680) = uVar15;
        auVar6._8_8_ = 0;
        auVar6._0_8_ = *(uint *)((int)register0x00000020 + -0x6a8);
        auVar6._16_8_ = *(undefined8 *)((int)register0x00000020 + -0x698);
        auVar6._24_8_ = 0;
        auVar6._32_8_ = *(undefined8 *)((int)register0x00000020 + -0x688);
        auVar6._40_8_ = 0;
        auVar6._48_8_ = mVar18.~r1.tab;
        auVar6._56_8_ = mVar18.~r1.data;
        return auVar6;
      }
      *(math_big_Int **)((int)register0x00000020 + -0x678) = mVar18.~r0;
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x71371f;
      tVar19 = time::time_Now();
      *(uint64 *)((int)register0x00000020 + -0x6b8) = tVar19.wall;
      *(int64 *)((int)register0x00000020 + -0x6c0) = tVar19.ext;
      *(time_Location **)((int)register0x00000020 + -0x10) = tVar19.loc;
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713746;
      time::time_Time_Add(tVar19);
      *(undefined8 *)((int)register0x00000020 + -0x6c8) = extraout_RAX_00;
      *(undefined8 *)((int)register0x00000020 + -0x6d0) = extraout_RBX_00;
      *(undefined8 *)((int)register0x00000020 + -0x18) = extraout_RCX_00;
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713785;
      tVar19.ext = *(undefined8 *)((int)register0x00000020 + -0x6c0);
      tVar19.wall = *(undefined8 *)((int)register0x00000020 + -0x6b8);
      tVar19.loc = *(time_Location **)((int)register0x00000020 + -0x10);
      time::time_Time_AddDate(tVar19);
      *(undefined8 *)((int)register0x00000020 + -0x6b8) = extraout_RAX_01;
      *(undefined8 *)((int)register0x00000020 + -0x6c0) = extraout_RBX_01;
      *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RCX_01;
      puVar12 = (undefined8 *)((int)register0x00000020 + -0x5f8);
      for (iVar8 = 0xb2; iVar8 != 0; iVar8 = iVar8 + -1) {
        *puVar12 = 0;
        puVar12 = puVar12 + (uint)bVar13 * -2 + 1;
      }
      *(undefined8 *)((int)register0x00000020 + -0x540) =
           *(undefined8 *)((int)register0x00000020 + -0x678);
      *(undefined8 *)((int)register0x00000020 + -0x380) = 0xc;
      *(undefined **)((int)register0x00000020 + -0x388) = &DAT_008218a4;
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x7137e6;
      pasVar2 = runtime::runtime_newobject(&_1_string___Array_type.Type);
      (*pasVar2)[0].len = 0xc;
      (*pasVar2)[0].str = &DAT_008218a4;
      *(undefined8 *)((int)register0x00000020 + -0x218) = 1;
      *(undefined8 *)((int)register0x00000020 + -0x210) = 1;
      *(string (**) [1])((int)register0x00000020 + -0x220) = pasVar2;
      *(undefined8 *)((int)register0x00000020 + -0x348) =
           *(undefined8 *)((int)register0x00000020 + -0x6c8);
      *(undefined8 *)((int)register0x00000020 + -0x340) =
           *(undefined8 *)((int)register0x00000020 + -0x6d0);
      *(undefined8 *)((int)register0x00000020 + -0x338) =
           *(undefined8 *)((int)register0x00000020 + -0x18);
      *(undefined8 *)((int)register0x00000020 + -0x330) =
           *(undefined8 *)((int)register0x00000020 + -0x6b8);
      *(undefined8 *)((int)register0x00000020 + -0x328) =
           *(undefined8 *)((int)register0x00000020 + -0x6c0);
      *(undefined8 *)((int)register0x00000020 + -800) =
           *(undefined8 *)((int)register0x00000020 + -0x10);
      *(undefined2 *)((int)register0x00000020 + -0x298) = 0x101;
      *(undefined8 *)((int)register0x00000020 + -0x318) = 0x21;
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x71389a;
      pacVar3 = runtime::runtime_newobject
                          (&crypto/x509::_2_crypto_x509_ExtKeyUsage___Array_type.Type);
      (*pacVar3)[0] = 2;
      (*pacVar3)[1] = 1;
      *(undefined8 *)((int)register0x00000020 + -0x2c0) = 2;
      *(undefined8 *)((int)register0x00000020 + -0x2b8) = 2;
      *(crypto_x509_ExtKeyUsage (**) [2])((int)register0x00000020 + -0x2c8) = pacVar3;
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713905;
      rand_00.data = DAT_00b34468;
      rand_00.tab = DAT_00b34460;
      priv.data = *(unsafe_Pointer *)((int)register0x00000020 + -0x668);
      priv.tab = (interface____itab *)&crypto/ecdsa::_crypto_ecdsa_PrivateKey___Pointer_type;
      pub.data = *(unsafe_Pointer *)((int)register0x00000020 + -0x668);
      pub.tab = (interface____itab *)&crypto/ecdsa::_crypto_ecdsa_PublicKey___Pointer_type;
      mVar22 = crypto/x509::crypto_x509_CreateCertificate
                         (rand_00,(crypto_x509_Certificate *)((int)register0x00000020 + -0x5f8),
                          (crypto_x509_Certificate *)((int)register0x00000020 + -0x5f8),pub,priv);
      if (mVar22.~r1.tab != (error_itab *)0x0) {
        *(char **)((int)register0x00000020 + -0x6a8) = pcVar14;
        *(undefined8 *)((int)register0x00000020 + -0x6a0) = uVar15;
        *(char **)((int)register0x00000020 + -0x698) = pcVar14;
        *(undefined8 *)((int)register0x00000020 + -0x690) = uVar15;
        *(char **)((int)register0x00000020 + -0x688) = pcVar14;
        *(undefined8 *)((int)register0x00000020 + -0x680) = uVar15;
        auVar5._8_8_ = 0;
        auVar5._0_8_ = *(uint *)((int)register0x00000020 + -0x6a8);
        auVar5._16_8_ = *(undefined8 *)((int)register0x00000020 + -0x698);
        auVar5._24_8_ = 0;
        auVar5._32_8_ = *(undefined8 *)((int)register0x00000020 + -0x688);
        auVar5._40_8_ = 0;
        auVar5._48_8_ = mVar22.~r1.tab;
        auVar5._56_8_ = mVar22.~r1.data;
        return auVar5;
      }
      *(int *)((int)register0x00000020 + -0x6f0) = mVar22.~r0.cap;
      *(int *)((int)register0x00000020 + -0x6f8) = mVar22.~r0.len;
      *(uint8 **)((int)register0x00000020 + -0x660) = mVar22.~r0.array;
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713937;
      key.data = *(unsafe_Pointer *)((int)register0x00000020 + -0x668);
      key.tab = (interface____itab *)&crypto/ecdsa::_crypto_ecdsa_PrivateKey___Pointer_type;
      mVar22 = crypto/x509::crypto_x509_MarshalPKCS8PrivateKey(key);
      if (mVar22.~r1.tab != (error_itab *)0x0) {
        *(char **)((int)register0x00000020 + -0x6a8) = pcVar14;
        *(undefined8 *)((int)register0x00000020 + -0x6a0) = uVar15;
        *(char **)((int)register0x00000020 + -0x698) = pcVar14;
        *(undefined8 *)((int)register0x00000020 + -0x690) = uVar15;
        *(char **)((int)register0x00000020 + -0x688) = pcVar14;
        *(undefined8 *)((int)register0x00000020 + -0x680) = uVar15;
        auVar4._8_8_ = 0;
        auVar4._0_8_ = *(uint *)((int)register0x00000020 + -0x6a8);
        auVar4._16_8_ = *(undefined8 *)((int)register0x00000020 + -0x698);
        auVar4._24_8_ = 0;
        auVar4._32_8_ = *(undefined8 *)((int)register0x00000020 + -0x688);
        auVar4._40_8_ = 0;
        auVar4._48_8_ = mVar22.~r1.tab;
        auVar4._56_8_ = mVar22.~r1.data;
        return auVar4;
      }
      *(int *)((int)register0x00000020 + -0x700) = mVar22.~r0.cap;
      *(int *)((int)register0x00000020 + -0x708) = mVar22.~r0.len;
      *(uint8 **)((int)register0x00000020 + -0x670) = mVar22.~r0.array;
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713975;
      _Var20.len = *(undefined8 *)((int)register0x00000020 + -0x6f8);
      _Var20.array = (uint8 *)*(undefined8 *)((int)register0x00000020 + -0x660);
      _Var20.cap = *(int *)((int)register0x00000020 + -0x6f0);
      crypto/sha256::crypto_sha256_Sum256(_Var20);
      *(undefined8 *)((int)register0x00000020 + -0x730) =
           *(undefined8 *)((int)register0x00000020 + -0x770);
      *(undefined8 *)((int)register0x00000020 + -0x728) =
           *(undefined8 *)((int)register0x00000020 + -0x768);
      *(undefined8 *)((int)register0x00000020 + -0x720) =
           *(undefined8 *)((int)register0x00000020 + -0x760);
      *(undefined8 *)((int)register0x00000020 + -0x718) =
           *(undefined8 *)((int)register0x00000020 + -0x758);
      (((encoding_pem_Block *)((int)register0x00000020 + -0x628))->Type).str = pcVar14;
      *(undefined8 *)((int)register0x00000020 + -0x620) = uVar15;
      *(char **)((int)register0x00000020 + -0x618) = pcVar14;
      *(undefined8 *)((int)register0x00000020 + -0x610) = uVar15;
      *(char **)((int)register0x00000020 + -0x608) = pcVar14;
      *(undefined8 *)((int)register0x00000020 + -0x600) = uVar15;
      *(undefined8 *)((int)register0x00000020 + -0x620) = 0xb;
      *(undefined **)((int)register0x00000020 + -0x628) = &DAT_0082133e;
      *(undefined8 *)((int)register0x00000020 + -0x608) =
           *(undefined8 *)((int)register0x00000020 + -0x6f8);
      *(undefined8 *)((int)register0x00000020 + -0x600) =
           *(undefined8 *)((int)register0x00000020 + -0x6f0);
      *(undefined8 *)((int)register0x00000020 + -0x610) =
           *(undefined8 *)((int)register0x00000020 + -0x660);
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x7139f2;
      _Var20 = encoding/pem::encoding_pem_EncodeToMemory
                         ((encoding_pem_Block *)((int)register0x00000020 + -0x628));
      *(uint8 **)((int)register0x00000020 + -0x20) = _Var20.array;
      *(int *)((int)register0x00000020 + -0x6d8) = _Var20.len;
      (((encoding_pem_Block *)((int)register0x00000020 + -0x658))->Type).str = pcVar14;
      *(undefined8 *)((int)register0x00000020 + -0x650) = uVar15;
      *(char **)((int)register0x00000020 + -0x648) = pcVar14;
      *(undefined8 *)((int)register0x00000020 + -0x640) = uVar15;
      *(char **)((int)register0x00000020 + -0x638) = pcVar14;
      *(undefined8 *)((int)register0x00000020 + -0x630) = uVar15;
      *(undefined8 *)((int)register0x00000020 + -0x650) = 0xb;
      *(char **)((int)register0x00000020 + -0x658) = "PRIVATE KEY";
      *(undefined8 *)((int)register0x00000020 + -0x638) =
           *(undefined8 *)((int)register0x00000020 + -0x708);
      *(undefined8 *)((int)register0x00000020 + -0x630) =
           *(undefined8 *)((int)register0x00000020 + -0x700);
      *(undefined8 *)((int)register0x00000020 + -0x640) =
           *(undefined8 *)((int)register0x00000020 + -0x670);
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713a65;
      _Var20 = encoding/pem::encoding_pem_EncodeToMemory
                         ((encoding_pem_Block *)((int)register0x00000020 + -0x658));
      *(uint8 **)((int)register0x00000020 + -0x28) = _Var20.array;
      *(int *)((int)register0x00000020 + -0x6e0) = _Var20.len;
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713a89;
      _Var21 = runtime::runtime_makeslice(&uint8___Uint8_type,0x40,0x40);
      iVar10 = _Var21.len;
      ptr = _Var21.array;
      iVar8 = 0;
      uVar9 = 0;
      while( true ) {
        if (0x1f < iVar8) {
          *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713c1a;
          sVar16 = runtime::runtime_slicebytetostring((runtime_tmpBuf *)0x0,ptr,0x40);
          *(char **)((int)register0x00000020 + -0x6b0) = sVar16.str;
          *(int *)((int)register0x00000020 + -0x710) = sVar16.len;
          *(char **)((int)register0x00000020 + -0x6a8) = pcVar14;
          *(undefined8 *)((int)register0x00000020 + -0x6a0) = uVar15;
          *(char **)((int)register0x00000020 + -0x698) = pcVar14;
          *(undefined8 *)((int)register0x00000020 + -0x690) = uVar15;
          *(char **)((int)register0x00000020 + -0x688) = pcVar14;
          *(undefined8 *)((int)register0x00000020 + -0x680) = uVar15;
          *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713c54;
          sVar16 = runtime::runtime_slicebytetostring
                             ((runtime_tmpBuf *)0x0,*(uint8 **)((int)register0x00000020 + -0x20),
                              *(int *)((int)register0x00000020 + -0x6d8));
          *(string *)((int)register0x00000020 + -0x6a8) = sVar16;
          *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713c7b;
          sVar16 = runtime::runtime_slicebytetostring
                             ((runtime_tmpBuf *)0x0,*(uint8 **)((int)register0x00000020 + -0x28),
                              *(int *)((int)register0x00000020 + -0x6e0));
          *(string *)((int)register0x00000020 + -0x698) = sVar16;
          *(undefined8 *)((int)register0x00000020 + -0x688) =
               *(undefined8 *)((int)register0x00000020 + -0x6b0);
          *(undefined8 *)((int)register0x00000020 + -0x680) =
               *(undefined8 *)((int)register0x00000020 + -0x710);
          return ZEXT4864(CONCAT840(*(undefined8 *)((int)register0x00000020 + -0x710),
                                    CONCAT832(*(undefined8 *)((int)register0x00000020 + -0x6b0),
                                              CONCAT824(sVar16.len,
                                                        CONCAT816(sVar16.str,
                                                                  *(undefined1 (*) [16])
                                                                   ((int)register0x00000020 + -0x6a8
                                                                   ))))));
        }
        bVar1 = *(byte *)((int)register0x00000020 + iVar8 + -0x730);
        if (0x3f < uVar9) goto LAB_00713ce9;
        ptr[uVar9] = (&DAT_00823024)[bVar1 >> 4];
        if (0x3f < uVar9 + 1) break;
        ptr[uVar9 + 1] = (&DAT_00823024)[bVar1 & 0xf];
        iVar8 = iVar8 + 1;
        uVar9 = uVar9 + 2;
      }
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713ce9;
      runtime::runtime_panicBounds(0x40,iVar10,0x40);
      iVar10 = extraout_RBX_02;
LAB_00713ce9:
      *(undefined8 *)((int)register0x00000020 + -0x778) = 0x713cf5;
      runtime::runtime_panicBounds(0x40,iVar10);
      register0x00000020 = (BADSPACEBASE *)((int)register0x00000020 + -0x770);
    }
    *(undefined8 *)((int)register0x00000020 + -8) = 0x713cfb;
    runtime::runtime_morestack_noctxt();
    unaff_RBP = puVar11;
  } while( true );
}

