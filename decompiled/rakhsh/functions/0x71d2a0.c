// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.runSessionWithIngress.func10
// address: 0x71d2a0
// body: available
// range: 0x71d2a0-0x71d474 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64790 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:302
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.runSessionWithIngress.func10() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

void pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_runSessionWithIngress_func10
               (_closure *_context)

{
  _closureF *p_Var1;
  _closureF *p_Var2;
  _closureF *p_Var3;
  _closureF *p_Var4;
  kcp_UDPSession *self;
  _closureF *p_Var5;
  sync_WaitGroup *self_00;
  pxcloud_next_internal_tunnel_Stats *self_01;
  runtime_itab *prVar6;
  uint uVar7;
  int iVar8;
  time_Time tVar9;
  undefined1 uStack0000000000000000;
  
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  p_Var1 = _context[6].F;
  p_Var2 = _context[3].F;
  p_Var3 = _context[4].F;
  p_Var4 = _context[2].F;
  self = (kcp_UDPSession *)_context[5].F;
  p_Var5 = _context[7].F;
  self_00 = (sync_WaitGroup *)_context[8].F;
  self_01 = (pxcloud_next_internal_tunnel_Stats *)_context[9].F;
  (**(code **)_context[1].F)();
  (*(code *)**(undefined8 **)(p_Var4 + 0x10))();
  tVar9 = time::time_Now();
  (**(code **)(p_Var2 + 0x38))(p_Var3,tVar9.wall,tVar9.ext,tVar9.loc);
  (**(code **)(p_Var2 + 0x18))(p_Var3);
  github.com/xtaci/kcp-go/v5::github_com_xtaci_kcp_go_v5___UDPSession__Close(self);
  if (p_Var1 == (_closureF *)0x0) {
    prVar6 = (runtime_itab *)0x0;
  }
  else {
    uVar7 = (uint)*(dword *)(p_Var1 + 0x10);
    do {
      iVar8 = (uVar7 & *(uint *)PTR_DAT_00b27a90) * 0x10;
      if (*(runtime__type **)(PTR_DAT_00b27a90 + iVar8 + 8) == *(runtime__type **)(p_Var1 + 8)) {
        prVar6 = *(runtime_itab **)(PTR_DAT_00b27a90 + iVar8 + 0x10);
        goto LAB_0071d373;
      }
      uVar7 = uVar7 + 1;
    } while (*(runtime__type **)(PTR_DAT_00b27a90 + iVar8 + 8) != (runtime__type *)0x0);
    prVar6 = runtime::runtime_typeAssert
                       ((internal_abi_TypeAssert *)&PTR_DAT_00b27a90,*(runtime__type **)(p_Var1 + 8)
                       );
  }
LAB_0071d373:
  if (prVar6 != (runtime_itab *)0x0) {
    tVar9 = time::time_Now();
    (*(code *)prVar6->Fun[0])(p_Var5,tVar9.wall,tVar9.ext,tVar9.loc);
  }
  sync::sync___WaitGroup__Wait(self_00);
  pxcloud_next_internal_tunnel___Stats__clearQueues(self_01);
  prVar6 = (runtime_itab *)0x0;
  if (p_Var1 != (_closureF *)0x0) {
    uVar7 = (uint)*(dword *)(p_Var1 + 0x10);
    do {
      iVar8 = (uVar7 & *(uint *)PTR_DAT_00b27ab0) * 0x10;
      if (*(runtime__type **)(PTR_DAT_00b27ab0 + iVar8 + 8) == *(runtime__type **)(p_Var1 + 8)) {
        prVar6 = *(runtime_itab **)(PTR_DAT_00b27ab0 + iVar8 + 0x10);
        goto LAB_0071d3d0;
      }
      uVar7 = uVar7 + 1;
    } while (*(runtime__type **)(PTR_DAT_00b27ab0 + iVar8 + 8) != (runtime__type *)0x0);
    prVar6 = runtime::runtime_typeAssert
                       ((internal_abi_TypeAssert *)&PTR_DAT_00b27ab0,*(runtime__type **)(p_Var1 + 8)
                       );
  }
LAB_0071d3d0:
  if (prVar6 != (runtime_itab *)0x0) {
    (*(code *)prVar6->Fun[0])(p_Var5,0,0,0);
  }
  return;
}

