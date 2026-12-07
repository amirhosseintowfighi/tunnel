// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*inputScheduler).next
// address: 0x715ae0
// body: available
// range: 0x715ae0-0x715ffd inclusive
// range: 0x716000-0x71622c inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a63be8 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/input.go:50
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*inputScheduler).next(8, struct?
   {8, 8}, 8, 8) ???
   Golang signature [recv_artificial, params_missing, return_info_missing]: func (*inputScheduler)
   next(???) ???
   Golang method in type *inputScheduler */

undefined1  [64]
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___inputScheduler__next(void *self)

{
  int iVar1;
  undefined8 in_RCX;
  int in_RBX;
  runtime_hchan *in_RSI;
  runtime_hchan *in_RDI;
  undefined1 auVar2 [64];
  undefined1 auVar3 [64];
  undefined1 auVar4 [64];
  undefined1 auVar5 [64];
  uint uVar6;
  undefined8 uVar7;
  multireturn_bool_bool_ mVar8;
  multireturn_int_bool_ mVar9;
  void *self_spill;
  int *piStack0000000000000018;
  int iStack0000000000000020;
  undefined8 uStack0000000000000028;
  runtime_hchan *prStack0000000000000030;
  runtime_hchan *prStack0000000000000038;
  uint16 local_304 [6];
  uint local_2f8;
  undefined8 uStack_2f0;
  uint local_2e8;
  undefined8 uStack_2e0;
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
  undefined8 uStack_220;
  uint local_218;
  undefined8 uStack_210;
  uint local_208;
  undefined8 uStack_200;
  uint local_1f8;
  undefined8 uStack_1f0;
  uint local_1e8;
  undefined8 uStack_1e0;
  uint local_1d8;
  undefined8 uStack_1d0;
  uint local_1c8;
  undefined1 uStack_1c0;
  undefined7 uStack_1bf;
  runtime_scase local_b8;
  runtime_hchan *local_a8;
  uint *puStack_a0;
  undefined8 local_98;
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
  
  uVar6 = 0;
  uVar7 = 0;
  piStack0000000000000018 = self;
  uStack0000000000000028 = in_RCX;
  iStack0000000000000020 = in_RBX;
  prStack0000000000000038 = in_RSI;
  prStack0000000000000030 = in_RDI;
  while (&local_2b8 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  uStack_1c0 = (undefined1)uVar7;
  uStack_1bf = (undefined7)((uint)uVar7 >> 8);
  local_1f8 = uVar6;
  uStack_1f0 = uVar7;
  local_1e8 = uVar6;
  uStack_1e0 = uVar7;
  local_1d8 = uVar6;
  uStack_1d0 = uVar7;
  local_1c8 = uVar6;
  iVar1 = (**(code **)(iStack0000000000000020 + 0x28))(uStack0000000000000028);
  if (iVar1 != 0) {
    return ZEXT4864(CONCAT840(uVar7,ZEXT840(uVar6)));
  }
  if (3 < *piStack0000000000000018) {
    local_48 = uVar6;
    uStack_40 = uVar7;
    local_38 = uVar6;
    uStack_30 = uVar7;
    local_28 = uVar6;
    uStack_20 = uVar7;
    local_18 = uVar6;
    uStack_10 = uVar7;
    mVar8 = runtime::runtime_selectnbrecv(&local_48,prStack0000000000000030);
    if (mVar8.~r0 != false) {
      local_238 = uVar6;
      uStack_230 = uVar7;
      local_228 = uVar6;
      uStack_220 = uVar7;
      local_218 = uVar6;
      uStack_210 = uVar7;
      local_208 = uVar6;
      uStack_200 = uVar7;
      if (mVar8.~r1 != false) {
        *piStack0000000000000018 = 0;
        local_238 = local_48;
        uStack_230 = uStack_40;
        local_228 = local_38;
        uStack_220 = uStack_30;
        local_218 = local_28;
        uStack_210 = uStack_20;
        local_208 = local_18;
        uStack_200 = uStack_10;
      }
      uStack_1c0 = (undefined1)uStack_200;
      auVar2._8_8_ = uStack_230;
      auVar2._0_8_ = local_238;
      auVar2._16_8_ = local_228;
      auVar2._24_8_ = uStack_220;
      auVar2._32_8_ = local_218;
      auVar2._40_8_ = uStack_210;
      auVar2._48_8_ = local_208;
      auVar2[0x38] = uStack_1c0;
      auVar2._57_7_ = 0;
      return auVar2;
    }
  }
  local_48 = uVar6;
  uStack_40 = uVar7;
  local_38 = uVar6;
  uStack_30 = uVar7;
  local_28 = uVar6;
  uStack_20 = uVar7;
  local_18 = uVar6;
  uStack_10 = uVar7;
  mVar8 = runtime::runtime_selectnbrecv(&local_48,prStack0000000000000038);
  if (mVar8.~r0 != false) {
    local_278 = uVar6;
    uStack_270 = uVar7;
    local_268 = uVar6;
    uStack_260 = uVar7;
    local_258 = uVar6;
    uStack_250 = uVar7;
    local_248 = uVar6;
    uStack_240 = uVar7;
    if (mVar8.~r1 != false) {
      *piStack0000000000000018 = *piStack0000000000000018 + 1;
      local_278 = local_48;
      uStack_270 = uStack_40;
      local_268 = local_38;
      uStack_260 = uStack_30;
      local_258 = local_28;
      uStack_250 = uStack_20;
      local_248 = local_18;
      uStack_240 = uStack_10;
    }
    uStack_1c0 = (undefined1)uStack_240;
    auVar3._8_8_ = uStack_270;
    auVar3._0_8_ = local_278;
    auVar3._16_8_ = local_268;
    auVar3._24_8_ = uStack_260;
    auVar3._32_8_ = local_258;
    auVar3._40_8_ = uStack_250;
    auVar3._48_8_ = local_248;
    auVar3[0x38] = uStack_1c0;
    auVar3._57_7_ = 0;
    return auVar3;
  }
  local_98 = (**(code **)(iStack0000000000000020 + 0x20))(uStack0000000000000028);
  puStack_a0 = &local_48;
  local_b8.elem = &local_88;
  local_a8 = prStack0000000000000038;
  local_b8.c = prStack0000000000000030;
  uStack_90 = uVar7;
  local_88 = uVar6;
  uStack_80 = uVar7;
  local_78 = uVar6;
  uStack_70 = uVar7;
  local_68 = uVar6;
  uStack_60 = uVar7;
  local_58 = uVar6;
  uStack_50 = uVar7;
  local_48 = uVar6;
  uStack_40 = uVar7;
  local_38 = uVar6;
  uStack_30 = uVar7;
  local_28 = uVar6;
  uStack_20 = uVar7;
  local_18 = uVar6;
  uStack_10 = uVar7;
  mVar9 = runtime::runtime_selectgo(&local_b8,local_304,(uintptr *)0x0,0,3,true);
  if (mVar9.~r0 == 0) {
    local_2f8 = uVar6;
    uStack_2f0 = uVar7;
    local_2e8 = uVar6;
    uStack_2e0 = uVar7;
    local_2d8 = uVar6;
    uStack_2d0 = uVar7;
    local_2c8 = uVar6;
    uStack_2c0 = uVar7;
    if (mVar9.~r1 != false) {
      *piStack0000000000000018 = 0;
      local_2f8 = local_88;
      uStack_2f0 = uStack_80;
      local_2e8 = local_78;
      uStack_2e0 = uStack_70;
      local_2d8 = local_68;
      uStack_2d0 = uStack_60;
      local_2c8 = local_58;
      uStack_2c0 = uStack_50;
    }
    uStack_1c0 = (undefined1)uStack_2c0;
    auVar4._8_8_ = uStack_2f0;
    auVar4._0_8_ = local_2f8;
    auVar4._16_8_ = local_2e8;
    auVar4._24_8_ = uStack_2e0;
    auVar4._32_8_ = local_2d8;
    auVar4._40_8_ = uStack_2d0;
    auVar4._48_8_ = local_2c8;
    auVar4[0x38] = uStack_1c0;
    auVar4._57_7_ = 0;
    return auVar4;
  }
  if (mVar9.~r0 != 1) {
    (**(code **)(iStack0000000000000020 + 0x28))(uStack0000000000000028);
    return ZEXT4864(CONCAT840(uVar7,ZEXT840(uVar6)));
  }
  local_2b8 = uVar6;
  uStack_2b0 = uVar7;
  local_2a8 = uVar6;
  uStack_2a0 = uVar7;
  local_298 = uVar6;
  uStack_290 = uVar7;
  local_288 = uVar6;
  uStack_280 = uVar7;
  if (mVar9.~r1 != false) {
    *piStack0000000000000018 = *piStack0000000000000018 + 1;
    local_2b8 = local_48;
    uStack_2b0 = uStack_40;
    local_2a8 = local_38;
    uStack_2a0 = uStack_30;
    local_298 = local_28;
    uStack_290 = uStack_20;
    local_288 = local_18;
    uStack_280 = uStack_10;
  }
  uStack_1c0 = (undefined1)uStack_280;
  auVar5._8_8_ = uStack_2b0;
  auVar5._0_8_ = local_2b8;
  auVar5._16_8_ = local_2a8;
  auVar5._24_8_ = uStack_2a0;
  auVar5._32_8_ = local_298;
  auVar5._40_8_ = uStack_290;
  auVar5._48_8_ = local_288;
  auVar5[0x38] = uStack_1c0;
  auVar5._57_7_ = 0;
  return auVar5;
}

