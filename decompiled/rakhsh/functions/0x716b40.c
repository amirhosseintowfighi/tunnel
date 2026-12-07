// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*receiveQueue).next
// address: 0x716b40
// body: available
// range: 0x716b40-0x716f64 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a63e60 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/receive.go:44
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*receiveQueue).next(8, struct?
   {8, 8}) ???
   Golang signature [params_missing, return_info_missing]: func (*receiveQueue) next(???) ???
   Golang method in type {@address 007c3700 *tunnel.receiveQueue} */

undefined1  [64]
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___receiveQueue__next
          (pxcloud_next_internal_tunnel_receiveQueue *self)

{
  sync_atomic_Uint64 *psVar1;
  pxcloud_next_internal_tunnel_Stats *ppVar2;
  time_Time t;
  uint extraout_RAX;
  time_Duration tVar3;
  undefined8 in_RCX;
  int in_RBX;
  undefined8 extraout_RSI;
  undefined1 auVar4 [64];
  undefined8 extraout_RCX;
  undefined8 extraout_RBX;
  undefined8 extraout_RDI;
  undefined1 auVar5 [64];
  undefined1 auVar6 [64];
  time_Location *extraout_R8;
  undefined8 extraout_R9;
  char extraout_R10B;
  uint uVar7;
  undefined8 uVar8;
  multireturn_int_bool_ mVar9;
  pxcloud_next_internal_tunnel_receiveQueue *self_spill;
  pxcloud_next_internal_tunnel_receiveQueue *ppStack0000000000000018;
  int iStack0000000000000020;
  undefined8 uStack0000000000000028;
  int local_178;
  uint16 local_130 [4];
  uint local_128;
  undefined8 uStack_120;
  uint local_118;
  undefined8 uStack_110;
  uint local_108;
  undefined8 uStack_100;
  uint local_f8;
  undefined1 uStack_f0;
  undefined7 uStack_ef;
  uint local_e8;
  undefined8 uStack_e0;
  undefined8 local_d8;
  undefined8 uStack_d0;
  undefined8 local_c8;
  time_Location *ptStack_c0;
  undefined8 local_b8;
  undefined8 uStack_b0;
  uint local_a8;
  undefined8 uStack_a0;
  undefined8 local_98;
  undefined8 uStack_90;
  undefined8 local_88;
  time_Location *ptStack_80;
  undefined8 local_78;
  char cStack_70;
  undefined7 uStack_6f;
  runtime_scase local_68;
  undefined8 local_58;
  undefined8 uStack_50;
  uint local_48;
  undefined8 uStack_40;
  uint local_38;
  undefined8 uStack_30;
  uint local_28;
  time_Location *ptStack_20;
  uint local_18;
  undefined8 uStack_10;
  
  uVar7 = 0;
  uVar8 = 0;
  ppStack0000000000000018 = self;
  uStack0000000000000028 = in_RCX;
  iStack0000000000000020 = in_RBX;
  while (&local_f8 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  uStack_f0 = (undefined1)uVar8;
  uStack_ef = (undefined7)((uint)uVar8 >> 8);
  local_128 = uVar7;
  uStack_120 = uVar8;
  local_118 = uVar7;
  uStack_110 = uVar8;
  local_108 = uVar7;
  uStack_100 = uVar8;
  local_f8 = uVar7;
  if (ppStack0000000000000018->legacy != false) {
    local_58 = (**(code **)(iStack0000000000000020 + 0x20))(uStack0000000000000028);
    local_68.c = ppStack0000000000000018->reliable;
    local_68.elem = &local_48;
    uStack_50 = uVar8;
    local_48 = uVar7;
    uStack_40 = uVar8;
    local_38 = uVar7;
    uStack_30 = uVar8;
    local_28 = uVar7;
    ptStack_20 = (time_Location *)uVar8;
    local_18 = uVar7;
    uStack_10 = uVar8;
    mVar9 = runtime::runtime_selectgo(&local_68,local_130,(uintptr *)0x0,0,2,true);
    if (mVar9.~r0 == 0) {
      uStack_f0 = (undefined1)uStack_10;
      auVar4._8_8_ = uStack_40;
      auVar4._0_8_ = local_48;
      auVar4._16_8_ = local_38;
      auVar4._24_8_ = uStack_30;
      auVar4._32_8_ = local_28;
      auVar4._40_8_ = ptStack_20;
      auVar4._48_8_ = local_18;
      auVar4[0x38] = uStack_f0;
      auVar4._57_7_ = 0;
      return auVar4;
    }
    (**(code **)(iStack0000000000000020 + 0x28))(uStack0000000000000028,mVar9.~r1);
    return ZEXT4864(CONCAT840(uVar8,ZEXT840(uVar7)));
  }
  while( true ) {
    local_48 = uVar7;
    uStack_40 = uVar8;
    local_38 = uVar7;
    uStack_30 = uVar8;
    local_28 = uVar7;
    ptStack_20 = (time_Location *)uVar8;
    local_18 = uVar7;
    uStack_10 = uVar8;
    pxcloud_next_internal_tunnel___packetScheduler__next(&ppStack0000000000000018->scheduler);
    uStack_10 = CONCAT71(uStack_6f,extraout_R10B);
    uStack_b0 = CONCAT71(uStack_6f,extraout_R10B);
    if (local_178 != 0) {
      auVar6._8_8_ = extraout_RBX;
      auVar6._0_8_ = extraout_RAX;
      auVar6._16_8_ = extraout_RCX;
      auVar6._24_8_ = extraout_RDI;
      auVar6._32_8_ = extraout_RSI;
      auVar6._40_8_ = extraout_R8;
      auVar6._48_8_ = extraout_R9;
      auVar6[0x38] = extraout_R10B;
      auVar6._57_7_ = 0;
      return auVar6;
    }
    local_e8 = extraout_RAX;
    uStack_e0 = extraout_RBX;
    local_d8 = extraout_RCX;
    uStack_d0 = extraout_RDI;
    local_c8 = extraout_RSI;
    ptStack_c0 = extraout_R8;
    local_b8 = extraout_R9;
    if (extraout_R10B != '\x02') break;
    t.ext = extraout_RSI;
    t.wall = extraout_RDI;
    t.loc = extraout_R8;
    local_a8 = extraout_RAX;
    uStack_a0 = extraout_RBX;
    local_98 = extraout_RCX;
    uStack_90 = extraout_RDI;
    local_88 = extraout_RSI;
    ptStack_80 = extraout_R8;
    local_78 = extraout_R9;
    cStack_70 = extraout_R10B;
    local_48 = extraout_RAX;
    uStack_40 = extraout_RBX;
    local_38 = extraout_RCX;
    uStack_30 = extraout_RDI;
    local_28 = extraout_RSI;
    ptStack_20 = extraout_R8;
    local_18 = extraout_R9;
    tVar3 = time::time_Since(t);
    if (tVar3 < 0x5f5e101) break;
    ppVar2 = ppStack0000000000000018->stats;
    LOCK();
    psVar1 = &ppVar2->Drops;
    psVar1->v = psVar1->v + 1;
    UNLOCK();
    LOCK();
    psVar1 = (ppVar2->diag).drops + 0x12;
    psVar1->v = psVar1->v + 1;
    UNLOCK();
  }
  uStack_f0 = (undefined1)uStack_b0;
  auVar5._8_8_ = uStack_e0;
  auVar5._0_8_ = local_e8;
  auVar5._16_8_ = local_d8;
  auVar5._24_8_ = uStack_d0;
  auVar5._32_8_ = local_c8;
  auVar5._40_8_ = ptStack_c0;
  auVar5._48_8_ = local_b8;
  auVar5[0x38] = uStack_f0;
  auVar5._57_7_ = 0;
  return auVar5;
}

