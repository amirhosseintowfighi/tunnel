// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*packetScheduler).next
// address: 0x716f80
// body: available
// range: 0x716f80-0x7177b8 inclusive
// range: 0x7177c0-0x717c8c inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a63eb8 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/scheduler.go:80
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*packetScheduler).next(8, struct?
   {8, 8}, 8, 8, 8, 8) ???
   Golang signature [params_missing, return_info_missing]: func (*packetScheduler) next(???) ???
   Golang method in type {@address 007da780 *tunnel.packetScheduler} */

undefined1  [64]
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___packetScheduler__next
          (pxcloud_next_internal_tunnel_packetScheduler *self)

{
  bool bVar1;
  bool bVar2;
  int iVar3;
  undefined8 in_RCX;
  runtime_hchan *prVar12;
  int in_RBX;
  runtime_hchan *in_RSI;
  runtime_hchan *in_RDI;
  undefined1 auVar4 [64];
  undefined1 auVar5 [64];
  undefined1 auVar6 [64];
  undefined1 auVar7 [64];
  undefined1 auVar8 [64];
  undefined1 auVar9 [64];
  undefined1 auVar10 [64];
  undefined1 auVar11 [64];
  runtime_hchan *in_R8;
  runtime_hchan *in_R9;
  uint uVar13;
  undefined8 uVar14;
  multireturn_int_bool_ mVar15;
  multireturn_bool_bool_ mVar16;
  pxcloud_next_internal_tunnel_packetScheduler *self_spill;
  pxcloud_next_internal_tunnel_packetScheduler *ppStack0000000000000018;
  int iStack0000000000000020;
  undefined8 uStack0000000000000028;
  runtime_hchan *prStack0000000000000030;
  runtime_hchan *prStack0000000000000038;
  runtime_hchan *prStack0000000000000040;
  runtime_hchan *prStack0000000000000048;
  uint16 local_2ec [10];
  uint local_2d8;
  undefined8 uStack_2d0;
  uint local_2c8;
  undefined8 uStack_2c0;
  uint local_2b8;
  undefined8 uStack_2b0;
  uint local_2a8;
  undefined8 uStack_2a0;
  uint local_298;
  undefined8 uStack_290;
  uint local_288;
  undefined8 uStack_280;
  uint local_278;
  undefined8 uStack_270;
  uint local_268;
  undefined8 uStack_260;
  uint local_258;
  undefined8 uStack_250;
  uint local_248;
  undefined8 uStack_240;
  uint local_238;
  undefined8 uStack_230;
  uint local_228;
  undefined1 uStack_220;
  undefined7 uStack_21f;
  uint local_218;
  undefined8 uStack_210;
  uint local_208;
  undefined8 uStack_200;
  uint local_1f8;
  undefined8 uStack_1f0;
  uint local_1e8;
  undefined8 uStack_1e0;
  runtime_scase local_158;
  runtime_hchan *local_148;
  uint *puStack_140;
  runtime_hchan *local_138;
  uint *puStack_130;
  runtime_hchan *local_128;
  uint *puStack_120;
  undefined8 local_118;
  undefined8 uStack_110;
  uint local_108;
  undefined8 uStack_100;
  uint local_f8;
  undefined8 uStack_f0;
  uint local_e8;
  undefined8 uStack_e0;
  uint local_d8;
  undefined8 uStack_d0;
  uint local_c8;
  undefined8 uStack_c0;
  uint local_b8;
  undefined8 uStack_b0;
  uint local_a8;
  undefined8 uStack_a0;
  uint local_98;
  undefined8 uStack_90;
  uint local_88;
  undefined8 uStack_80;
  uint local_78;
  undefined8 uStack_70;
  uint local_68;
  undefined8 uStack_60;
  uint local_58;
  undefined8 uStack_50;
  uint local_48;
  undefined8 uStack_40;
  uint local_38;
  undefined8 uStack_30;
  uint local_28;
  undefined8 uStack_20;
  uint local_18;
  undefined8 uStack_10;
  
  uVar13 = 0;
  uVar14 = 0;
  ppStack0000000000000018 = self;
  uStack0000000000000028 = in_RCX;
  iStack0000000000000020 = in_RBX;
  prStack0000000000000038 = in_RSI;
  prStack0000000000000030 = in_RDI;
  prStack0000000000000040 = in_R8;
  prStack0000000000000048 = in_R9;
  while (&uStack_2a0 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  uStack_220 = (undefined1)uVar14;
  uStack_21f = (undefined7)((uint)uVar14 >> 8);
  local_258 = uVar13;
  uStack_250 = uVar14;
  local_248 = uVar13;
  uStack_240 = uVar14;
  local_238 = uVar13;
  uStack_230 = uVar14;
  local_228 = uVar13;
  iVar3 = (**(code **)(iStack0000000000000020 + 0x28))(uStack0000000000000028);
  if (iVar3 != 0) {
    return ZEXT4864(CONCAT840(uVar14,ZEXT840(uVar13)));
  }
  local_48 = uVar13;
  uStack_40 = uVar14;
  local_38 = uVar13;
  uStack_30 = uVar14;
  local_28 = uVar13;
  uStack_20 = uVar14;
  local_18 = uVar13;
  uStack_10 = uVar14;
  mVar16 = runtime::runtime_selectnbrecv(&local_48,prStack0000000000000030);
  if (mVar16.~r0 != false) {
    uStack_220 = (undefined1)uStack_10;
    auVar11._8_8_ = uStack_40;
    auVar11._0_8_ = local_48;
    auVar11._16_8_ = local_38;
    auVar11._24_8_ = uStack_30;
    auVar11._32_8_ = local_28;
    auVar11._40_8_ = uStack_20;
    auVar11._48_8_ = local_18;
    auVar11[0x38] = uStack_220;
    auVar11._57_7_ = 0;
    return auVar11;
  }
  if (3 < ppStack0000000000000018->gameBurst) {
    bVar1 = ppStack0000000000000018->bulkNext;
    prVar12 = prStack0000000000000040;
    if (bVar1 != false) {
      prVar12 = prStack0000000000000048;
    }
    local_298 = uVar13;
    uStack_290 = uVar14;
    local_288 = uVar13;
    uStack_280 = uVar14;
    local_278 = uVar13;
    uStack_270 = uVar14;
    local_268 = uVar13;
    uStack_260 = uVar14;
    local_48 = uVar13;
    uStack_40 = uVar14;
    local_38 = uVar13;
    uStack_30 = uVar14;
    local_28 = uVar13;
    uStack_20 = uVar14;
    local_18 = uVar13;
    uStack_10 = uVar14;
    mVar16 = runtime::runtime_selectnbrecv(&local_48,prVar12);
    prVar12 = prStack0000000000000048;
    if (bVar1 != false) {
      prVar12 = prStack0000000000000040;
    }
    if (mVar16.~r0 == false) {
      local_48 = uVar13;
      uStack_40 = uVar14;
      local_38 = uVar13;
      uStack_30 = uVar14;
      local_28 = uVar13;
      uStack_20 = uVar14;
      local_18 = uVar13;
      uStack_10 = uVar14;
      mVar16 = runtime::runtime_selectnbrecv(&local_48,prVar12);
      if (mVar16.~r0 == false) {
        bVar2 = false;
        local_298 = uVar13;
        uStack_290 = uVar14;
        local_288 = uVar13;
        uStack_280 = uVar14;
        local_278 = uVar13;
        uStack_270 = uVar14;
        local_268 = uVar13;
        uStack_260 = uVar14;
      }
      else {
        local_218 = local_48;
        uStack_210 = uStack_40;
        local_208 = local_38;
        uStack_200 = uStack_30;
        local_1f8 = local_28;
        uStack_1f0 = uStack_20;
        local_1e8 = local_18;
        uStack_1e0 = uStack_10;
        ppStack0000000000000018->gameBurst = 0;
        ppStack0000000000000018->bulkNext = bVar1;
        local_298 = local_48;
        uStack_290 = uStack_40;
        local_288 = local_38;
        uStack_280 = uStack_30;
        local_278 = local_28;
        uStack_270 = uStack_20;
        local_268 = local_18;
        uStack_260 = uStack_10;
        bVar2 = true;
      }
    }
    else {
      local_218 = local_48;
      uStack_210 = uStack_40;
      local_208 = local_38;
      uStack_200 = uStack_30;
      local_1f8 = local_28;
      uStack_1f0 = uStack_20;
      local_1e8 = local_18;
      uStack_1e0 = uStack_10;
      ppStack0000000000000018->gameBurst = 0;
      ppStack0000000000000018->bulkNext = (bool)(bVar1 ^ 1);
      local_298 = local_48;
      uStack_290 = uStack_40;
      local_288 = local_38;
      uStack_280 = uStack_30;
      local_278 = local_28;
      uStack_270 = uStack_20;
      local_268 = local_18;
      uStack_260 = uStack_10;
      bVar2 = true;
    }
    if (bVar2) {
      uStack_220 = (undefined1)uStack_260;
      auVar10._8_8_ = uStack_290;
      auVar10._0_8_ = local_298;
      auVar10._16_8_ = local_288;
      auVar10._24_8_ = uStack_280;
      auVar10._32_8_ = local_278;
      auVar10._40_8_ = uStack_270;
      auVar10._48_8_ = local_268;
      auVar10[0x38] = uStack_220;
      auVar10._57_7_ = 0;
      return auVar10;
    }
  }
  local_48 = uVar13;
  uStack_40 = uVar14;
  local_38 = uVar13;
  uStack_30 = uVar14;
  local_28 = uVar13;
  uStack_20 = uVar14;
  local_18 = uVar13;
  uStack_10 = uVar14;
  mVar16 = runtime::runtime_selectnbrecv(&local_48,prStack0000000000000038);
  if (mVar16.~r0 != false) {
    if (ppStack0000000000000018->gameBurst < 4) {
      ppStack0000000000000018->gameBurst = ppStack0000000000000018->gameBurst + 1;
    }
    uStack_220 = (undefined1)uStack_10;
    auVar4._8_8_ = uStack_40;
    auVar4._0_8_ = local_48;
    auVar4._16_8_ = local_38;
    auVar4._24_8_ = uStack_30;
    auVar4._32_8_ = local_28;
    auVar4._40_8_ = uStack_20;
    auVar4._48_8_ = local_18;
    auVar4[0x38] = uStack_220;
    auVar4._57_7_ = 0;
    return auVar4;
  }
  bVar1 = ppStack0000000000000018->bulkNext;
  prVar12 = prStack0000000000000040;
  if (bVar1 != false) {
    prVar12 = prStack0000000000000048;
  }
  local_2d8 = uVar13;
  uStack_2d0 = uVar14;
  local_2c8 = uVar13;
  uStack_2c0 = uVar14;
  local_2b8 = uVar13;
  uStack_2b0 = uVar14;
  local_2a8 = uVar13;
  uStack_2a0 = uVar14;
  local_48 = uVar13;
  uStack_40 = uVar14;
  local_38 = uVar13;
  uStack_30 = uVar14;
  local_28 = uVar13;
  uStack_20 = uVar14;
  local_18 = uVar13;
  uStack_10 = uVar14;
  mVar16 = runtime::runtime_selectnbrecv(&local_48,prVar12);
  prVar12 = prStack0000000000000048;
  if (bVar1 != false) {
    prVar12 = prStack0000000000000040;
  }
  if (mVar16.~r0 == false) {
    local_48 = uVar13;
    uStack_40 = uVar14;
    local_38 = uVar13;
    uStack_30 = uVar14;
    local_28 = uVar13;
    uStack_20 = uVar14;
    local_18 = uVar13;
    uStack_10 = uVar14;
    mVar16 = runtime::runtime_selectnbrecv(&local_48,prVar12);
    if (mVar16.~r0 == false) {
      bVar2 = false;
      local_2d8 = uVar13;
      uStack_2d0 = uVar14;
      local_2c8 = uVar13;
      uStack_2c0 = uVar14;
      local_2b8 = uVar13;
      uStack_2b0 = uVar14;
      local_2a8 = uVar13;
      uStack_2a0 = uVar14;
    }
    else {
      local_218 = local_48;
      uStack_210 = uStack_40;
      local_208 = local_38;
      uStack_200 = uStack_30;
      local_1f8 = local_28;
      uStack_1f0 = uStack_20;
      local_1e8 = local_18;
      uStack_1e0 = uStack_10;
      ppStack0000000000000018->gameBurst = 0;
      ppStack0000000000000018->bulkNext = bVar1;
      local_2d8 = local_48;
      uStack_2d0 = uStack_40;
      local_2c8 = local_38;
      uStack_2c0 = uStack_30;
      local_2b8 = local_28;
      uStack_2b0 = uStack_20;
      local_2a8 = local_18;
      uStack_2a0 = uStack_10;
      bVar2 = true;
    }
  }
  else {
    local_218 = local_48;
    uStack_210 = uStack_40;
    local_208 = local_38;
    uStack_200 = uStack_30;
    local_1f8 = local_28;
    uStack_1f0 = uStack_20;
    local_1e8 = local_18;
    uStack_1e0 = uStack_10;
    ppStack0000000000000018->gameBurst = 0;
    ppStack0000000000000018->bulkNext = (bool)(bVar1 ^ 1);
    local_2d8 = local_48;
    uStack_2d0 = uStack_40;
    local_2c8 = local_38;
    uStack_2c0 = uStack_30;
    local_2b8 = local_28;
    uStack_2b0 = uStack_20;
    local_2a8 = local_18;
    uStack_2a0 = uStack_10;
    bVar2 = true;
  }
  if (bVar2) {
    uStack_220 = (undefined1)uStack_2a0;
    auVar9._8_8_ = uStack_2d0;
    auVar9._0_8_ = local_2d8;
    auVar9._16_8_ = local_2c8;
    auVar9._24_8_ = uStack_2c0;
    auVar9._32_8_ = local_2b8;
    auVar9._40_8_ = uStack_2b0;
    auVar9._48_8_ = local_2a8;
    auVar9[0x38] = uStack_220;
    auVar9._57_7_ = 0;
    return auVar9;
  }
  local_118 = (**(code **)(iStack0000000000000020 + 0x20))
                        (uStack0000000000000028,prStack0000000000000048);
  puStack_120 = &local_48;
  puStack_130 = &local_88;
  puStack_140 = &local_c8;
  local_158.elem = &local_108;
  local_128 = prStack0000000000000030;
  local_138 = prStack0000000000000038;
  local_148 = prStack0000000000000040;
  local_158.c = prStack0000000000000048;
  uStack_110 = uVar14;
  local_108 = uVar13;
  uStack_100 = uVar14;
  local_f8 = uVar13;
  uStack_f0 = uVar14;
  local_e8 = uVar13;
  uStack_e0 = uVar14;
  local_d8 = uVar13;
  uStack_d0 = uVar14;
  local_c8 = uVar13;
  uStack_c0 = uVar14;
  local_b8 = uVar13;
  uStack_b0 = uVar14;
  local_a8 = uVar13;
  uStack_a0 = uVar14;
  local_98 = uVar13;
  uStack_90 = uVar14;
  local_88 = uVar13;
  uStack_80 = uVar14;
  local_78 = uVar13;
  uStack_70 = uVar14;
  local_68 = uVar13;
  uStack_60 = uVar14;
  local_58 = uVar13;
  uStack_50 = uVar14;
  local_48 = uVar13;
  uStack_40 = uVar14;
  local_38 = uVar13;
  uStack_30 = uVar14;
  local_28 = uVar13;
  uStack_20 = uVar14;
  local_18 = uVar13;
  uStack_10 = uVar14;
  mVar15 = runtime::runtime_selectgo(&local_158,local_2ec,(uintptr *)0x0,0,5,true);
  iVar3 = mVar15.~r0;
  if (iVar3 == 0) {
    ppStack0000000000000018->gameBurst = 0;
    ppStack0000000000000018->bulkNext = false;
    uStack_220 = (undefined1)uStack_d0;
    auVar8._8_8_ = uStack_100;
    auVar8._0_8_ = local_108;
    auVar8._16_8_ = local_f8;
    auVar8._24_8_ = uStack_f0;
    auVar8._32_8_ = local_e8;
    auVar8._40_8_ = uStack_e0;
    auVar8._48_8_ = local_d8;
    auVar8[0x38] = uStack_220;
    auVar8._57_7_ = 0;
    return auVar8;
  }
  if (iVar3 == 1) {
    ppStack0000000000000018->gameBurst = 0;
    ppStack0000000000000018->bulkNext = true;
    uStack_220 = (undefined1)uStack_90;
    auVar7._8_8_ = uStack_c0;
    auVar7._0_8_ = local_c8;
    auVar7._16_8_ = local_b8;
    auVar7._24_8_ = uStack_b0;
    auVar7._32_8_ = local_a8;
    auVar7._40_8_ = uStack_a0;
    auVar7._48_8_ = local_98;
    auVar7[0x38] = uStack_220;
    auVar7._57_7_ = 0;
    return auVar7;
  }
  if (iVar3 == 2) {
    if (ppStack0000000000000018->gameBurst < 4) {
      ppStack0000000000000018->gameBurst = ppStack0000000000000018->gameBurst + 1;
    }
    uStack_220 = (undefined1)uStack_50;
    auVar5._8_8_ = uStack_80;
    auVar5._0_8_ = local_88;
    auVar5._16_8_ = local_78;
    auVar5._24_8_ = uStack_70;
    auVar5._32_8_ = local_68;
    auVar5._40_8_ = uStack_60;
    auVar5._48_8_ = local_58;
    auVar5[0x38] = uStack_220;
    auVar5._57_7_ = 0;
    return auVar5;
  }
  if (iVar3 == 3) {
    uStack_220 = (undefined1)uStack_10;
    auVar6._8_8_ = uStack_40;
    auVar6._0_8_ = local_48;
    auVar6._16_8_ = local_38;
    auVar6._24_8_ = uStack_30;
    auVar6._32_8_ = local_28;
    auVar6._40_8_ = uStack_20;
    auVar6._48_8_ = local_18;
    auVar6[0x38] = uStack_220;
    auVar6._57_7_ = 0;
    return auVar6;
  }
  (**(code **)(iStack0000000000000020 + 0x28))(uStack0000000000000028,mVar15.~r1);
  return ZEXT4864(CONCAT840(uVar14,ZEXT840(uVar13)));
}

