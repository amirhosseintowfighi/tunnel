// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.validateConfig
// address: 0x70b5a0
// body: available
// range: 0x70b5a0-0x70b6d8 inclusive
// range: 0x70b6e0-0x70beb3 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a61e80 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/carrier.go:43
   Golang stacktrace signature: func pxcloud-next/internal/carrier.validateConfig() ??? */

undefined1  [64]
pxcloud-next/internal/carrier::pxcloud_next_internal_carrier_validateConfig
          (char *param_1,int param_2,char *param_3,int param_4,int param_5,int param_6)

{
  string s;
  string s_00;
  char extraout_AL;
  char extraout_AL_00;
  bool bVar1;
  char cVar2;
  errors_errorString *peVar3;
  int iVar4;
  undefined1 *puVar9;
  undefined1 auVar5 [64];
  undefined1 auVar6 [64];
  undefined1 auVar7 [64];
  undefined1 auVar8 [64];
  undefined8 uVar10;
  undefined8 uVar11;
  string format;
  error eVar12;
  string format_00;
  string format_01;
  net_IP self;
  net_IP self_00;
  net_IP self_01;
  net_IP self_02;
  __uint8 _Var13;
  net_IP self_03;
  net_IP self_04;
  char *pcStack0000000000000018;
  int iStack0000000000000020;
  char *pcStack0000000000000028;
  int iStack0000000000000030;
  int iStack0000000000000038;
  int iStack0000000000000040;
  undefined1 local_100 [16];
  undefined1 local_f0 [32];
  int local_d0;
  int local_c8;
  int local_c0;
  int local_b8;
  int local_b0;
  int local_a8;
  undefined1 *local_a0;
  undefined1 *local_98;
  undefined1 *local_90;
  undefined1 *local_88;
  undefined8 local_80;
  undefined8 uStack_78;
  undefined8 local_70;
  undefined8 uStack_68;
  undefined8 local_60;
  undefined8 uStack_58;
  undefined2 local_50;
  undefined2 local_4e;
  undefined4 uStack_4c;
  uint8 *local_48;
  int iStack_40;
  int local_38;
  undefined8 uStack_30;
  undefined8 local_28;
  undefined8 uStack_20;
  undefined8 local_18;
  uint8 *local_10;
  
  uVar10 = 0;
  uVar11 = 0;
  pcStack0000000000000018 = param_1;
  pcStack0000000000000028 = param_3;
  iStack0000000000000020 = param_2;
  iStack0000000000000038 = param_5;
  iStack0000000000000030 = param_4;
  iStack0000000000000040 = param_6;
  while (&local_b0 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  local_50 = (undefined2)uVar11;
  local_4e = (undefined2)((uint)uVar11 >> 0x10);
  uStack_4c = (undefined4)((uint)uVar11 >> 0x20);
  s.len = iStack0000000000000020;
  s.str = pcStack0000000000000018;
  local_80 = uVar10;
  uStack_78 = uVar11;
  local_70 = uVar10;
  uStack_68 = uVar11;
  local_60 = uVar10;
  uStack_58 = uVar10;
  local_48 = (uint8 *)uVar10;
  iStack_40 = uVar11;
  local_38 = uVar10;
  uStack_30 = uVar11;
  local_28 = uVar10;
  uStack_20 = uVar10;
  local_18 = uVar11;
  net::net_parseIP(s);
  if (extraout_AL == '\0') {
    local_88 = (undefined1 *)0x0;
    local_b8 = 0;
  }
  else {
    local_88 = local_f0;
    local_b8 = 0x10;
  }
  s_00.len = iStack0000000000000030;
  s_00.str = pcStack0000000000000028;
  net::net_parseIP(s_00);
  if (extraout_AL_00 == '\0') {
    local_90 = (undefined1 *)0x0;
    local_c0 = 0;
  }
  else {
    local_90 = local_100;
    local_c0 = 0x10;
  }
  if (local_88 == (undefined1 *)0x0) {
    bVar1 = true;
  }
  else {
    if (local_b8 == 4) {
      puVar9 = local_88;
    }
    else {
      if (local_b8 == 0x10) {
        for (iVar4 = 0; iVar4 < 10; iVar4 = iVar4 + 1) {
          if (local_88[iVar4] != '\0') goto LAB_0070be04;
        }
        if ((local_88[10] == -1) && (local_88[0xb] == -1)) {
          puVar9 = local_88 + 0xc;
          goto LAB_0070be06;
        }
      }
LAB_0070be04:
      puVar9 = (undefined1 *)0x0;
    }
LAB_0070be06:
    if (puVar9 == (undefined1 *)0x0) {
      bVar1 = true;
    }
    else {
      self_04.len = local_b8;
      self_04.array = local_88;
      self_04.cap = local_b8;
      bVar1 = net::net_IP_IsUnspecified(self_04);
    }
  }
  if (bVar1 == false) {
    self.len = local_b8;
    self.array = local_88;
    self.cap = local_b8;
    bVar1 = net::net_IP_IsMulticast(self);
    if (bVar1) {
      cVar2 = '\x01';
    }
    else {
      self_00.len = local_b8;
      self_00.array = local_88;
      self_00.cap = local_b8;
      cVar2 = net::net_IP_Equal(self_00);
    }
  }
  else {
    cVar2 = '\x01';
  }
  if (cVar2 != '\0') {
    format.len = 0x30;
    format.str = "local_ip must be a specific unicast IPv4 address";
    eVar12 = fmt::fmt_errorf(format,(__any)ZEXT824(0));
    if (eVar12.tab == (error_itab *)0x0) {
      peVar3 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
      (peVar3->s).len = 0x30;
      (peVar3->s).str = "local_ip must be a specific unicast IPv4 address";
    }
    local_50 = (undefined2)local_18;
    local_4e = (undefined2)((uint)local_18 >> 0x10);
    auVar5._8_8_ = iStack_40;
    auVar5._0_8_ = local_48;
    auVar5._16_8_ = local_38;
    auVar5._24_8_ = uStack_30;
    auVar5._32_8_ = local_28;
    auVar5._40_8_ = uStack_20;
    auVar5._48_2_ = local_50;
    auVar5._50_6_ = 0;
    auVar5._56_2_ = local_4e;
    auVar5._58_6_ = 0;
    return auVar5;
  }
  if (local_90 == (undefined1 *)0x0) {
    bVar1 = true;
  }
  else {
    if (local_c0 == 4) {
      puVar9 = local_90;
    }
    else {
      if (local_c0 == 0x10) {
        for (iVar4 = 0; iVar4 < 10; iVar4 = iVar4 + 1) {
          if (local_90[iVar4] != '\0') goto LAB_0070bda6;
        }
        if ((local_90[10] == -1) && (local_90[0xb] == -1)) {
          puVar9 = local_90 + 0xc;
          goto LAB_0070bda8;
        }
      }
LAB_0070bda6:
      puVar9 = (undefined1 *)0x0;
    }
LAB_0070bda8:
    if (puVar9 == (undefined1 *)0x0) {
      bVar1 = true;
    }
    else {
      self_03.len = local_c0;
      self_03.array = local_90;
      self_03.cap = local_c0;
      bVar1 = net::net_IP_IsUnspecified(self_03);
    }
  }
  if (bVar1 == false) {
    self_01.len = local_c0;
    self_01.array = local_90;
    self_01.cap = local_c0;
    bVar1 = net::net_IP_IsMulticast(self_01);
    if (bVar1) {
      cVar2 = '\x01';
    }
    else {
      self_02.len = local_c0;
      self_02.array = local_90;
      self_02.cap = local_c0;
      cVar2 = net::net_IP_Equal(self_02);
    }
  }
  else {
    cVar2 = '\x01';
  }
  if (cVar2 != '\0') {
    format_01.len = 0x2f;
    format_01.str = "peer_ip must be a specific unicast IPv4 address";
    eVar12 = fmt::fmt_errorf(format_01,(__any)ZEXT824(0));
    if (eVar12.tab == (error_itab *)0x0) {
      peVar3 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
      (peVar3->s).len = 0x2f;
      (peVar3->s).str = "peer_ip must be a specific unicast IPv4 address";
    }
    local_50 = (undefined2)local_18;
    local_4e = (undefined2)((uint)local_18 >> 0x10);
    auVar7._8_8_ = iStack_40;
    auVar7._0_8_ = local_48;
    auVar7._16_8_ = local_38;
    auVar7._24_8_ = uStack_30;
    auVar7._32_8_ = local_28;
    auVar7._40_8_ = uStack_20;
    auVar7._48_2_ = local_50;
    auVar7._50_6_ = 0;
    auVar7._56_2_ = local_4e;
    auVar7._58_6_ = 0;
    return auVar7;
  }
  if ((0xfffe < iStack0000000000000038 - 1U) || (0xfffe < iStack0000000000000040 - 1U)) {
    format_00.len = 0x29;
    format_00.str = "raw TCP ports must be between 1 and 65535";
    eVar12 = fmt::fmt_errorf(format_00,(__any)ZEXT824(0));
    if (eVar12.tab == (error_itab *)0x0) {
      peVar3 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
      (peVar3->s).len = 0x29;
      (peVar3->s).str = "raw TCP ports must be between 1 and 65535";
    }
    local_50 = (undefined2)local_18;
    local_4e = (undefined2)((uint)local_18 >> 0x10);
    auVar6._8_8_ = iStack_40;
    auVar6._0_8_ = local_48;
    auVar6._16_8_ = local_38;
    auVar6._24_8_ = uStack_30;
    auVar6._32_8_ = local_28;
    auVar6._40_8_ = uStack_20;
    auVar6._48_2_ = local_50;
    auVar6._50_6_ = 0;
    auVar6._56_2_ = local_4e;
    auVar6._58_6_ = 0;
    return auVar6;
  }
  puVar9 = local_88;
  iVar4 = local_b8;
  if (local_b8 != 4) {
    if (local_b8 == 0x10) {
      for (iVar4 = 0; iVar4 < 10; iVar4 = iVar4 + 1) {
        if (local_88[iVar4] != '\0') goto LAB_0070bd6c;
      }
      if ((local_88[10] == -1) && (local_88[0xb] == -1)) {
        puVar9 = local_88 + 0xc;
        iVar4 = 4;
        goto LAB_0070bb18;
      }
    }
LAB_0070bd6c:
    iVar4 = 0;
    puVar9 = (undefined1 *)0x0;
  }
LAB_0070bb18:
  if (iVar4 == 0) {
    local_10 = (uint8 *)0x0;
    local_a8 = 0;
    local_b0 = 0;
  }
  else {
    local_c8 = iVar4;
    local_98 = puVar9;
    _Var13 = runtime::runtime_growslice((unsafe_Pointer)0x0,iVar4,0,iVar4,&uint8___Uint8_type);
    local_a8 = _Var13.cap;
    local_b0 = _Var13.len;
    local_10 = _Var13.array;
    puVar9 = local_98;
    iVar4 = local_c8;
  }
  runtime::runtime_memmove(local_10,puVar9,iVar4);
  local_48 = local_10;
  iStack_40 = local_b0;
  local_38 = local_a8;
  if (local_c0 == 4) {
    iVar4 = 4;
    puVar9 = local_90;
  }
  else {
    if (local_c0 == 0x10) {
      for (iVar4 = 0; iVar4 < 10; iVar4 = iVar4 + 1) {
        if (local_90[iVar4] != '\0') goto LAB_0070bd33;
      }
      if ((local_90[10] == -1) && (local_90[0xb] == -1)) {
        iVar4 = 4;
        puVar9 = local_90 + 0xc;
        goto LAB_0070bbed;
      }
    }
LAB_0070bd33:
    iVar4 = 0;
    puVar9 = (undefined1 *)0x0;
  }
LAB_0070bbed:
  if (iVar4 == 0) {
    local_10 = (uint8 *)0x0;
    local_a8 = 0;
    local_b0 = 0;
  }
  else {
    local_d0 = iVar4;
    local_a0 = puVar9;
    _Var13 = runtime::runtime_growslice((unsafe_Pointer)0x0,iVar4,0,iVar4,&uint8___Uint8_type);
    local_a8 = _Var13.cap;
    local_b0 = _Var13.len;
    local_10 = _Var13.array;
    puVar9 = local_a0;
    iVar4 = local_d0;
  }
  runtime::runtime_memmove(local_10,puVar9,iVar4);
  auVar8._8_8_ = iStack_40;
  auVar8._0_8_ = local_48;
  auVar8._16_8_ = local_38;
  auVar8._24_8_ = local_10;
  auVar8._32_8_ = local_b0;
  auVar8._40_8_ = local_a8;
  auVar8._48_2_ = (short)iStack0000000000000038;
  auVar8._50_6_ = 0;
  auVar8._56_2_ = (short)iStack0000000000000040;
  auVar8._58_6_ = 0;
  return auVar8;
}

