// rea decompile_all
// name: pxcloud-next/internal/entitlement::pxcloud-next/internal/entitlement.verify
// address: 0x56d4c0
// body: available
// range: 0x56d4c0-0x56e3a7 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a2a550 "Flags: []"}
   Golang source: pxcloud-next/internal/entitlement/entitlement.go:136
   Golang stacktrace signature: [partial] func pxcloud-next/internal/entitlement.verify(struct? {8,
   8, 8}, struct? {8, 8, 8}, struct? {8, 8, 8}, struct? {8, ...}, ...) ??? */

undefined1  [16]
pxcloud-next/internal/entitlement::pxcloud_next_internal_entitlement_verify
          (undefined8 param_1,undefined8 param_2,undefined8 param_3,undefined8 param_4,
          undefined8 param_5,undefined8 param_6,undefined8 param_7,int param_8,int param_9,
          sdword *param_10,int param_11,undefined8 param_12,int param_13,undefined8 param_14,
          int param_15,internal_runtime_maps_Map *param_16,int param_17)

{
  encoding_base64_Encoding *peVar1;
  encoding_base64_Encoding *peVar2;
  bool bVar3;
  char extraout_AL;
  char extraout_AL_00;
  byte bVar4;
  undefined8 extraout_RAX;
  undefined8 extraout_RAX_00;
  errors_errorString *peVar5;
  int *piVar6;
  int iVar7;
  uint uVar8;
  encoding_base64_Encoding *peVar9;
  undefined8 extraout_RAX_01;
  int iVar10;
  char *pcVar11;
  int extraout_RCX;
  int extraout_RCX_00;
  unsafe_Pointer y;
  int extraout_RCX_01;
  undefined4 *puVar12;
  crypto_ed25519_Options **ppcVar13;
  encoding_base64_Encoding *peVar14;
  undefined8 extraout_RBX;
  undefined8 extraout_RBX_00;
  int extraout_RBX_01;
  sdword sVar15;
  undefined8 extraout_RSI;
  int extraout_RDI;
  int extraout_RDI_00;
  undefined8 extraout_RDI_01;
  undefined8 uVar16;
  undefined8 extraout_RDI_02;
  int extraout_RDI_03;
  undefined **ppuVar17;
  bool bVar18;
  undefined1 auVar19 [16];
  error eVar20;
  undefined1 auVar21 [16];
  undefined1 auVar22 [16];
  undefined1 auVar23 [16];
  undefined1 auVar24 [16];
  undefined1 auVar25 [16];
  undefined1 auVar26 [16];
  undefined1 auVar27 [16];
  undefined1 auVar28 [16];
  undefined1 auVar29 [16];
  string s;
  undefined1 auVar30 [16];
  undefined1 auVar31 [16];
  undefined1 auVar32 [16];
  string s_00;
  undefined1 auVar33 [16];
  undefined1 auVar34 [16];
  crypto_ed25519_PublicKey publicKey;
  __byte privateKey;
  string ky;
  string ky_00;
  string ky_01;
  string ky_02;
  string ky_03;
  string ky_04;
  string ky_05;
  string ky_06;
  string ky_07;
  string ky_08;
  __byte message;
  __byte seed;
  __byte sig;
  undefined8 uStack0000000000000048;
  undefined8 uStack0000000000000050;
  undefined8 uStack0000000000000058;
  undefined8 uStack0000000000000060;
  undefined8 uStack0000000000000068;
  undefined8 uStack0000000000000070;
  undefined8 uStack0000000000000078;
  int iStack0000000000000080;
  int iStack0000000000000088;
  crypto_ed25519_Options *pcVar35;
  undefined8 uStack_498;
  undefined4 local_450;
  undefined4 uStack_44c;
  undefined4 uStack_448;
  undefined4 uStack_444;
  crypto_ed25519_Options *local_440;
  char acStack_436 [6];
  char *local_430;
  int iStack_428;
  char *local_420;
  int iStack_418;
  char *local_410;
  int iStack_408;
  char *local_400;
  int iStack_3f8;
  char *local_3f0;
  int iStack_3e8;
  char *local_3e0;
  int iStack_3d8;
  undefined8 local_3d0;
  undefined4 uStack_3c8;
  undefined4 uStack_3c4;
  encoding_base64_Encoding local_3c0;
  encoding_base64_Encoding local_278;
  undefined8 local_130;
  undefined8 local_128;
  int local_120;
  int local_118;
  int local_110;
  int local_108;
  int local_100;
  int local_f8;
  internal_abi_Type *local_f0;
  internal_abi_Type *local_e8;
  int local_e0;
  int local_d8;
  undefined8 local_d0;
  internal_runtime_maps_Map *local_c8;
  undefined8 local_c0;
  char *local_b8;
  char *local_b0;
  char *local_a8;
  char *local_a0;
  char *local_98;
  unsafe_Pointer local_90;
  undefined **local_88;
  undefined8 local_80;
  undefined8 local_78;
  char *local_70;
  int local_68;
  char *local_60;
  undefined8 local_58;
  undefined *local_50;
  undefined8 local_48;
  undefined *local_40;
  undefined8 local_38;
  crypto_ed25519_Options local_30;
  struct___Role_string__json___role_____Key_string__json___license_key_____Private_string__json___private_key_____
  *local_18;
  struct___Payload_map_string_interface_____json___payload_____Signature_string__json___signature_____
  *local_10;
  
  pcVar11 = (char *)0x0;
  iVar10 = 0;
  uStack0000000000000048 = param_1;
  uStack0000000000000058 = param_3;
  uStack0000000000000050 = param_2;
  uStack0000000000000068 = param_5;
  uStack0000000000000060 = param_4;
  uStack0000000000000070 = param_6;
  uStack0000000000000078 = param_7;
  iStack0000000000000080 = param_8;
  iStack0000000000000088 = param_9;
  while (&local_420 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  local_10 = runtime::runtime_newobject
                       (&struct___Payload_map_string_interface_____json___payload_____Signature_string__json___signature________Struct_type
                         .Type);
  auVar19 = pxcloud_next_internal_entitlement_decode
                      (uStack0000000000000048,uStack0000000000000050,uStack0000000000000058,
                       &
                       _struct___Payload_map_string_interface_____json___payload_____Signature_string__json___signature________Pointer_type
                       ,local_10);
  if (auVar19._0_8_ != 0) {
    return auVar19;
  }
  local_c8 = local_10->Payload;
  pxcloud_next_internal_entitlement_canonical(&map_string_interface______Map_type);
  if (extraout_RDI != 0) {
    auVar19._8_8_ = extraout_RSI;
    auVar19._0_8_ = extraout_RDI;
    return auVar19;
  }
  sVar15 = 5;
  peVar1 = &local_278;
  peVar2 = DAT_00b33e00;
  local_128 = extraout_RBX;
  local_120 = extraout_RCX;
  local_c0 = extraout_RAX;
  do {
    peVar14 = peVar2;
    peVar9 = peVar1;
    uVar16 = *(undefined8 *)(peVar14->encode + 8);
    *(undefined8 *)peVar9->encode = *(undefined8 *)peVar14->encode;
    *(undefined8 *)(peVar9->encode + 8) = uVar16;
    uVar16 = *(undefined8 *)(peVar14->encode + 0x18);
    *(undefined8 *)(peVar9->encode + 0x10) = *(undefined8 *)(peVar14->encode + 0x10);
    *(undefined8 *)(peVar9->encode + 0x18) = uVar16;
    uVar16 = *(undefined8 *)(peVar14->encode + 0x28);
    *(undefined8 *)(peVar9->encode + 0x20) = *(undefined8 *)(peVar14->encode + 0x20);
    *(undefined8 *)(peVar9->encode + 0x28) = uVar16;
    uVar16 = *(undefined8 *)(peVar14->encode + 0x38);
    *(undefined8 *)(peVar9->encode + 0x30) = *(undefined8 *)(peVar14->encode + 0x30);
    *(undefined8 *)(peVar9->encode + 0x38) = uVar16;
    sVar15 = sVar15 + -1;
    peVar1 = (encoding_base64_Encoding *)peVar9->decodeMap;
    peVar2 = (encoding_base64_Encoding *)peVar14->decodeMap;
  } while (sVar15 != 0);
  uVar16 = *(undefined8 *)peVar14->decodeMap;
  *(undefined8 *)(peVar9->encode + 0x38) = *(undefined8 *)(peVar14->encode + 0x38);
  *(undefined8 *)peVar9->decodeMap = uVar16;
  local_278.strict = true;
  encoding/base64::encoding_base64___Encoding__DecodeString(&local_278);
  if ((extraout_RDI_00 != 0) || (iStack0000000000000080 != 0x20)) {
LAB_0056d697:
    peVar5 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar5->s).len = 0x19;
    (peVar5->s).str = &DAT_00826f21;
    auVar21._8_8_ = peVar5;
    auVar21._0_8_ = &errors::_errors_errorString__implements__error__itab;
    return auVar21;
  }
  local_30.Hash = 0;
  pcVar35 = &local_30;
  publicKey.len = 0x20;
  publicKey.array = (uint8 *)uStack0000000000000078;
  publicKey.cap = iStack0000000000000088;
  message.len = local_128;
  message.array = (uint8 *)local_c0;
  message.cap = local_120;
  sig.len = extraout_RBX_00;
  sig.array = (uint8 *)extraout_RAX_00;
  sig.cap = extraout_RCX_00;
  local_30.Context.str = pcVar11;
  local_30.Context.len = iVar10;
  eVar20 = crypto/ed25519::crypto_ed25519_VerifyWithOptions(publicKey,message,sig,pcVar35);
  if (eVar20.tab != (error_itab *)0x0) goto LAB_0056d697;
  auVar19 = pxcloud_next_internal_entitlement_number(local_c8,"schema",6);
  if (auVar19._8_8_ == 0) {
    if (auVar19._0_8_ == 2) {
      ky.len = 7;
      ky.str = "product";
      piVar6 = runtime::runtime_mapaccess1_faststr(&map_string_interface______Map_type,local_c8,ky);
      if ((internal_abi_Type *)*piVar6 == &string___String_type) {
        bVar3 = runtime::runtime_efaceeq
                          (&string___String_type,&gostr_pxcloud_tunnel,(unsafe_Pointer)piVar6[1]);
        bVar18 = !bVar3;
      }
      else {
        bVar18 = true;
      }
    }
    else {
      bVar18 = true;
    }
  }
  else {
    bVar18 = true;
  }
  if (bVar18) {
LAB_0056d799:
    peVar5 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar5->s).len = 0x10;
    (peVar5->s).str = &DAT_00823054;
    auVar22._8_8_ = peVar5;
    auVar22._0_8_ = &errors::_errors_errorString__implements__error__itab;
    return auVar22;
  }
  ky_00.len = 5;
  ky_00.str = "valid";
  piVar6 = runtime::runtime_mapaccess1_faststr(&map_string_interface______Map_type,local_c8,ky_00);
  if ((internal_abi_Type *)*piVar6 == &bool___Bool_type) {
    bVar3 = runtime::runtime_efaceeq(&bool___Bool_type,&DAT_0084d5a8,(unsafe_Pointer)piVar6[1]);
    bVar18 = !bVar3;
  }
  else {
    bVar18 = true;
  }
  if (bVar18) goto LAB_0056d799;
  auVar19 = pxcloud_next_internal_entitlement_number(local_c8,"issued_at",9);
  local_118 = auVar19._0_8_;
  if ((auVar19._8_8_ != 0) || (param_17 + 300 < local_118)) {
    peVar5 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar5->s).len = 0x1a;
    (peVar5->s).str = &DAT_00827691;
    auVar23._8_8_ = peVar5;
    auVar23._0_8_ = &errors::_errors_errorString__implements__error__itab;
    return auVar23;
  }
  auVar19 = pxcloud_next_internal_entitlement_number(local_c8,"lease_until",0xb);
  local_d8 = auVar19._0_8_;
  if ((((auVar19._8_8_ != 0) || (local_d8 <= local_118)) || (0x5460 < local_d8 - local_118)) ||
     (local_d8 <= param_17)) {
    peVar5 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar5->s).len = 0x15;
    (peVar5->s).str =
         "license lease expiredinvalid host identitypeer identity missingKCP frame exceeds MTUobserved_peak_packetsconfigure TUN: %s: %wblock device requiredread-only file systempackage not installedlink has been severedstate not recoverabletrace/breakpoint trapuser defined signal 1user defined signal 2virtual timer expired/proc/self/setgroups"
    ;
    auVar24._8_8_ = peVar5;
    auVar24._0_8_ = &errors::_errors_errorString__implements__error__itab;
    return auVar24;
  }
  local_48 = 0xd;
  local_50 = &DAT_00821f8c;
  local_38 = 0xe;
  local_40 = &DAT_00822518;
  ppuVar17 = &local_50;
  iVar7 = 0;
  uVar16 = extraout_RDI_01;
  while (iVar7 < 2) {
    local_e0 = iVar7;
    local_88 = ppuVar17;
    auVar19 = pxcloud_next_internal_entitlement_number
                        (local_c8,*ppuVar17,ppuVar17[1],uVar16,local_d8);
    if ((auVar19._8_8_ != 0) || (auVar19._0_8_ != 0x5460)) {
      peVar5 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
      (peVar5->s).len = 0x16;
      (peVar5->s).str = &DAT_00825894;
      auVar25._8_8_ = peVar5;
      auVar25._0_8_ = &errors::_errors_errorString__implements__error__itab;
      return auVar25;
    }
    ppuVar17 = local_88 + 2;
    uVar16 = extraout_RDI_02;
    iVar7 = local_e0 + 1;
  }
  ky_01.len = 4;
  ky_01.str = "kind";
  piVar6 = runtime::runtime_mapaccess1_faststr(&map_string_interface______Map_type,local_c8,ky_01);
  y = (unsafe_Pointer)piVar6[1];
  bVar18 = (internal_abi_Type *)*piVar6 == &string___String_type;
  if (bVar18) {
    local_e8 = (internal_abi_Type *)*piVar6;
    local_90 = y;
    bVar3 = runtime::runtime_efaceeq(&string___String_type,&gostr_subscription,y);
    if (!bVar3) {
      bVar18 = local_e8 == &string___String_type;
      y = local_90;
      goto LAB_0056da22;
    }
    auVar19 = pxcloud_next_internal_entitlement_number(local_c8,"expires_at",10);
    uVar8 = auVar19._0_8_;
    if ((((auVar19._8_8_ != 0) || (0x20000000000000 < uVar8)) || (0x545f < (int)(param_17 - uVar8)))
       || (0x5460 < (int)(local_d8 - uVar8))) {
      peVar5 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
      (peVar5->s).len = 0x1a;
      (peVar5->s).str = &DAT_008276ab;
      auVar28._8_8_ = peVar5;
      auVar28._0_8_ = &errors::_errors_errorString__implements__error__itab;
      return auVar28;
    }
  }
  else {
LAB_0056da22:
    if ((!bVar18) ||
       (bVar3 = runtime::runtime_efaceeq(&string___String_type,&gostr_perpetual,y), !bVar3)) {
      peVar5 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
      (peVar5->s).len = 0x18;
      (peVar5->s).str = &DAT_0082682a;
      auVar26._8_8_ = peVar5;
      auVar26._0_8_ = &errors::_errors_errorString__implements__error__itab;
      return auVar26;
    }
    ky_02.len = 10;
    ky_02.str = "expires_at";
    piVar6 = runtime::runtime_mapaccess1_faststr(&map_string_interface______Map_type,local_c8,ky_02)
    ;
    if (*piVar6 != 0) {
      peVar5 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
      (peVar5->s).len = 0x18;
      (peVar5->s).str = &DAT_00826812;
      auVar27._8_8_ = peVar5;
      auVar27._0_8_ = &errors::_errors_errorString__implements__error__itab;
      return auVar27;
    }
  }
  local_18 = runtime::runtime_newobject
                       (&struct___Role_string__json___role_____Key_string__json___license_key_____Private_string__json___private_key________Struct_type
                         .Type);
  auVar19 = pxcloud_next_internal_entitlement_decode
                      (uStack0000000000000060,uStack0000000000000068,uStack0000000000000070,
                       &
                       _struct___Role_string__json___role_____Key_string__json___license_key_____Private_string__json___private_key________Pointer_type
                       ,local_18);
  if (auVar19._0_8_ != 0) {
    return auVar19;
  }
  sVar15 = 5;
  peVar1 = &local_3c0;
  peVar2 = DAT_00b33e00;
  do {
    peVar14 = peVar2;
    peVar9 = peVar1;
    uVar16 = *(undefined8 *)(peVar14->encode + 8);
    *(undefined8 *)peVar9->encode = *(undefined8 *)peVar14->encode;
    *(undefined8 *)(peVar9->encode + 8) = uVar16;
    uVar16 = *(undefined8 *)(peVar14->encode + 0x18);
    *(undefined8 *)(peVar9->encode + 0x10) = *(undefined8 *)(peVar14->encode + 0x10);
    *(undefined8 *)(peVar9->encode + 0x18) = uVar16;
    uVar16 = *(undefined8 *)(peVar14->encode + 0x28);
    *(undefined8 *)(peVar9->encode + 0x20) = *(undefined8 *)(peVar14->encode + 0x20);
    *(undefined8 *)(peVar9->encode + 0x28) = uVar16;
    uVar16 = *(undefined8 *)(peVar14->encode + 0x38);
    *(undefined8 *)(peVar9->encode + 0x30) = *(undefined8 *)(peVar14->encode + 0x30);
    *(undefined8 *)(peVar9->encode + 0x38) = uVar16;
    sVar15 = sVar15 + -1;
    peVar1 = (encoding_base64_Encoding *)peVar9->decodeMap;
    peVar2 = (encoding_base64_Encoding *)peVar14->decodeMap;
  } while (sVar15 != 0);
  uVar16 = *(undefined8 *)peVar14->decodeMap;
  *(undefined8 *)(peVar9->encode + 0x38) = *(undefined8 *)(peVar14->encode + 0x38);
  *(undefined8 *)peVar9->decodeMap = uVar16;
  local_3c0.strict = true;
  encoding/base64::encoding_base64___Encoding__DecodeString(&local_3c0);
  if ((extraout_RDI_03 != 0) || (extraout_RBX_01 != 0x20)) {
    peVar5 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar5->s).len = 0x15;
    (peVar5->s).str =
         "invalid host identitypeer identity missingKCP frame exceeds MTUobserved_peak_packetsconfigure TUN: %s: %wblock device requiredread-only file systempackage not installedlink has been severedstate not recoverabletrace/breakpoint trapuser defined signal 1user defined signal 2virtual timer expired/proc/self/setgroups"
    ;
    auVar32._8_8_ = peVar5;
    auVar32._0_8_ = &errors::_errors_errorString__implements__error__itab;
    return auVar32;
  }
  privateKey.len = 0x40;
  privateKey.array = (uint8 *)&local_410;
  privateKey.cap = 0x40;
  seed.len = 0x20;
  seed.array = (uint8 *)extraout_RAX_01;
  seed.cap = extraout_RCX_01;
  local_410 = pcVar11;
  iStack_408 = iVar10;
  local_400 = pcVar11;
  iStack_3f8 = iVar10;
  local_3f0 = pcVar11;
  iStack_3e8 = iVar10;
  local_3e0 = pcVar11;
  iStack_3d8 = iVar10;
  crypto/ed25519::crypto_ed25519_newKeyFromSeed(privateKey,seed);
  local_430 = local_3f0;
  iStack_428 = iStack_3e8;
  local_420 = local_3e0;
  iStack_418 = iStack_3d8;
  auVar29 = encoding/base64::encoding_base64___Encoding__EncodeToString(DAT_00b33e00);
  local_130 = auVar29._8_8_;
  local_d0 = auVar29._0_8_;
  if (param_11 != 6) {
LAB_0056e06c:
    peVar5 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar5->s).len = 0x13;
    (peVar5->s).str =
         "invalid engine rolereliable_queue_fullbad file descriptortoo many open filesdirectory not emptydevice not a streamdisk quota exceededillegal instructionstopped (tty input)/proc/self/uid_map"
    ;
    auVar31._8_8_ = peVar5;
    auVar31._0_8_ = &errors::_errors_errorString__implements__error__itab;
    return auVar31;
  }
  if ((*param_10 == 0x65696c63) && ((short)param_10[1] == 0x746e)) {
    local_b8 = "B";
  }
  else {
    if ((*param_10 != 0x76726573) || ((short)param_10[1] != 0x7265)) goto LAB_0056e06c;
    local_b8 = "A";
  }
  if ((local_18->Key).len == 0) {
    bVar4 = 1;
  }
  else if ((local_18->Role).len == 1) {
    bVar4 = runtime::runtime_memequal((local_18->Role).str,local_b8,1);
    auVar29._8_8_ = local_130;
    auVar29._0_8_ = local_d0;
    bVar4 = bVar4 ^ 1;
  }
  else {
    bVar4 = 1;
  }
  local_130 = auVar29._8_8_;
  local_d0 = auVar29._0_8_;
  if (bVar4 == 0) {
    local_58 = 1;
    ky_03.len = 4;
    ky_03.str = "role";
    local_60 = local_b8;
    piVar6 = runtime::runtime_mapaccess1_faststr(&map_string_interface______Map_type,local_c8,ky_03)
    ;
    if ((internal_abi_Type *)*piVar6 == &string___String_type) {
      bVar3 = runtime::runtime_efaceeq(&string___String_type,&local_60,(unsafe_Pointer)piVar6[1]);
      bVar18 = !bVar3;
    }
    else {
      bVar18 = true;
    }
    auVar29._8_8_ = local_130;
    auVar29._0_8_ = local_d0;
    if (bVar18) {
      bVar18 = true;
    }
    else {
      local_70 = (local_18->Key).str;
      local_68 = (local_18->Key).len;
      ky_04.len = 10;
      ky_04.str = "license_id";
      piVar6 = runtime::runtime_mapaccess1_faststr
                         (&map_string_interface______Map_type,local_c8,ky_04);
      auVar29._8_8_ = local_130;
      auVar29._0_8_ = local_d0;
      if ((internal_abi_Type *)*piVar6 == &string___String_type) {
        bVar3 = runtime::runtime_efaceeq(&string___String_type,&local_70,(unsafe_Pointer)piVar6[1]);
        auVar29._8_8_ = local_130;
        auVar29._0_8_ = local_d0;
        bVar18 = !bVar3;
      }
      else {
        bVar18 = true;
      }
    }
  }
  else {
    bVar18 = true;
  }
  local_130 = auVar29._8_8_;
  local_d0 = auVar29._0_8_;
  if (bVar18) {
LAB_0056e03b:
    local_130 = auVar29._8_8_;
    local_d0 = auVar29._0_8_;
    peVar5 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar5->s).len = 0x1e;
    (peVar5->s).str = &DAT_008294ab;
    auVar30._8_8_ = peVar5;
    auVar30._0_8_ = &errors::_errors_errorString__implements__error__itab;
    return auVar30;
  }
  ky_05.len = 8;
  ky_05.str = "host_key";
  local_80 = local_d0;
  local_78 = local_130;
  piVar6 = runtime::runtime_mapaccess1_faststr(&map_string_interface______Map_type,local_c8,ky_05);
  if ((internal_abi_Type *)*piVar6 == &string___String_type) {
    bVar3 = runtime::runtime_efaceeq(&string___String_type,&local_80,(unsafe_Pointer)piVar6[1]);
    bVar18 = !bVar3;
  }
  else {
    bVar18 = true;
  }
  auVar29._8_8_ = local_130;
  auVar29._0_8_ = local_d0;
  if (bVar18) goto LAB_0056e03b;
  ky_06.len = 4;
  ky_06.str = "ip_a";
  piVar6 = runtime::runtime_mapaccess1_faststr(&map_string_interface______Map_type,local_c8,ky_06);
  local_f0 = (internal_abi_Type *)*piVar6;
  if (local_f0 == &string___String_type) {
    local_98 = *(char **)piVar6[1];
    local_f8 = ((undefined8 *)piVar6[1])[1];
  }
  else {
    local_f8 = 0;
    local_98 = (char *)0x0;
  }
  ky_07.len = 4;
  ky_07.str = "ip_b";
  piVar6 = runtime::runtime_mapaccess1_faststr(&map_string_interface______Map_type,local_c8,ky_07);
  if ((internal_abi_Type *)*piVar6 == &string___String_type) {
    local_a0 = *(char **)piVar6[1];
    local_100 = ((undefined8 *)piVar6[1])[1];
  }
  else {
    local_100 = 0;
    local_a0 = (char *)0x0;
  }
  if (local_f0 == &string___String_type) {
    if ((internal_abi_Type *)*piVar6 == &string___String_type) {
      s.len = local_f8;
      s.str = local_98;
      net::net_parseIP(s);
      local_3d0 = pcVar35;
      local_440 = pcVar35;
      if (extraout_AL == '\0') {
        iVar10 = 0;
        ppcVar13 = (crypto_ed25519_Options **)0x0;
      }
      else {
        iVar10 = 0x10;
        ppcVar13 = &local_440;
      }
      if (iVar10 != 4) {
        if (iVar10 == 0x10) {
          for (iVar10 = 0; iVar10 < 10; iVar10 = iVar10 + 1) {
            if (*(char *)(iVar10 + (int)ppcVar13) != '\0') goto LAB_0056e30c;
          }
          if ((*(char *)((int)ppcVar13 + 10) == -1) && (*(char *)((int)ppcVar13 + 0xb) == -1)) {
            ppcVar13 = (crypto_ed25519_Options **)((int)ppcVar13 + 0xc);
            goto LAB_0056e2f1;
          }
        }
LAB_0056e30c:
        ppcVar13 = (crypto_ed25519_Options **)0x0;
      }
LAB_0056e2f1:
      bVar18 = ppcVar13 == (crypto_ed25519_Options **)0x0;
    }
    else {
      bVar18 = true;
    }
  }
  else {
    bVar18 = true;
  }
  if (bVar18) goto LAB_0056e131;
  s_00.len = local_100;
  s_00.str = local_a0;
  net::net_parseIP(s_00);
  local_3d0 = pcVar35;
  pcVar35 = local_3d0;
  local_3d0._0_4_ = SUB84(pcVar35,0);
  local_3d0._4_4_ = (undefined4)((uint)pcVar35 >> 0x20);
  uStack_3c8 = (undefined4)uStack_498;
  uStack_3c4 = (undefined4)((uint)uStack_498 >> 0x20);
  local_450 = (undefined4)local_3d0;
  uStack_44c = local_3d0._4_4_;
  uStack_448 = uStack_3c8;
  uStack_444 = uStack_3c4;
  if (extraout_AL_00 == '\0') {
    iVar10 = 0;
    puVar12 = (undefined4 *)0x0;
  }
  else {
    iVar10 = 0x10;
    puVar12 = &local_450;
  }
  if (iVar10 != 4) {
    if (iVar10 == 0x10) {
      for (iVar10 = 0; iVar10 < 10; iVar10 = iVar10 + 1) {
        if (*(char *)((int)puVar12 + iVar10) != '\0') goto LAB_0056e2c1;
      }
      if ((*(char *)((int)puVar12 + 10) == -1) && (*(char *)((int)puVar12 + 0xb) == -1)) {
        puVar12 = puVar12 + 3;
        goto LAB_0056e162;
      }
    }
LAB_0056e2c1:
    puVar12 = (undefined4 *)0x0;
  }
LAB_0056e162:
  local_3d0 = pcVar35;
  if (puVar12 != (undefined4 *)0x0) {
    if (*local_b8 == 'B') {
      local_108 = local_100;
      local_a8 = local_a0;
      iVar10 = local_f8;
      pcVar11 = local_98;
    }
    else {
      local_108 = local_f8;
      local_a8 = local_98;
      iVar10 = local_100;
      pcVar11 = local_a0;
    }
    if (param_13 == local_108) {
      local_110 = iVar10;
      local_b0 = pcVar11;
      bVar4 = runtime::runtime_memequal(param_12,local_a8,param_13);
      bVar4 = bVar4 ^ 1;
      iVar10 = local_110;
      pcVar11 = local_b0;
    }
    else {
      bVar4 = 1;
    }
    if (bVar4 == 0) {
      if (param_15 == iVar10) {
        bVar4 = runtime::runtime_memequal(param_14,pcVar11,param_15);
        bVar4 = bVar4 ^ 1;
      }
      else {
        bVar4 = 1;
      }
      if ((bVar4 == 0) &&
         (ky_08.len = local_108, ky_08.str = local_a8,
         pcVar11 = runtime::runtime_mapaccess1_faststr(&map_string_bool___Map_type,param_16,ky_08),
         *pcVar11 != '\0')) {
        return ZEXT816(0);
      }
    }
    peVar5 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar5->s).len = 0x2a;
    (peVar5->s).str = &DAT_0082f2fa;
    auVar34._8_8_ = peVar5;
    auVar34._0_8_ = &errors::_errors_errorString__implements__error__itab;
    return auVar34;
  }
LAB_0056e131:
  peVar5 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
  (peVar5->s).len = 0x16;
  (peVar5->s).str = &DAT_008258aa;
  auVar33._8_8_ = peVar5;
  auVar33._0_8_ = &errors::_errors_errorString__implements__error__itab;
  return auVar33;
}

