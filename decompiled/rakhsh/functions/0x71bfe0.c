// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.runSessionWithIngress.func15
// address: 0x71bfe0
// body: available
// range: 0x71bfe0-0x71c1ce inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64620 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:443
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.runSessionWithIngress.func15() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

error pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_runSessionWithIngress_func15
                (struct___F_uintptr__X0__tunnel_receiveQueue__X1_context_Context__X2_io_Writer__
                 *_context)

{
  io_Writer_itab *piVar1;
  pxcloud_next_internal_tunnel_receiveQueue *self;
  error eVar2;
  __uint8 _Var3;
  undefined8 extraout_RAX;
  undefined8 extraout_RAX_00;
  runtime_itab *prVar4;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RBX;
  undefined8 extraout_RBX_00;
  undefined8 extraout_RSI;
  undefined8 extraout_RDI;
  undefined8 extraout_R8;
  undefined8 extraout_R9;
  uint uVar5;
  int iVar6;
  undefined1 extraout_R10B;
  time_Time self_00;
  multireturn_int_error_ mVar7;
  error_itab *in_stack_ffffffffffffff20;
  unsafe_Pointer in_stack_ffffffffffffff28;
  int in_stack_ffffffffffffff30;
  unsafe_Pointer local_60;
  unsafe_Pointer local_58;
  runtime_itab *local_50;
  undefined8 local_48;
  undefined8 uStack_40;
  undefined8 local_38;
  undefined8 uStack_30;
  undefined8 local_28;
  undefined8 uStack_20;
  undefined8 local_18;
  undefined1 uStack_10;
  
  while (&local_60 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  piVar1 = (_context->X2).tab;
  local_60 = (_context->X2).data;
  local_58 = (_context->X1).data;
  self = _context->X0;
  do {
    pxcloud_next_internal_tunnel___receiveQueue__next(self);
    eVar2.data = in_stack_ffffffffffffff28;
    eVar2.tab = in_stack_ffffffffffffff20;
    if (in_stack_ffffffffffffff20 != (error_itab *)0x0) {
      return eVar2;
    }
    local_48 = extraout_RAX;
    uStack_40 = extraout_RBX;
    local_38 = extraout_RCX;
    uStack_30 = extraout_RDI;
    local_28 = extraout_RSI;
    uStack_20 = extraout_R8;
    local_18 = extraout_R9;
    uStack_10 = extraout_R10B;
    if (piVar1 == (io_Writer_itab *)0x0) {
      prVar4 = (runtime_itab *)0x0;
    }
    else {
      uVar5 = (uint)piVar1->Hash;
      do {
        iVar6 = (uVar5 & *(uint *)PTR_DAT_00b27a70) * 0x10;
        if (*(runtime__type **)(PTR_DAT_00b27a70 + iVar6 + 8) == piVar1->Type) {
          prVar4 = *(runtime_itab **)(PTR_DAT_00b27a70 + iVar6 + 0x10);
          goto LAB_0071c0ef;
        }
        uVar5 = uVar5 + 1;
      } while (*(runtime__type **)(PTR_DAT_00b27a70 + iVar6 + 8) != (runtime__type *)0x0);
      prVar4 = runtime::runtime_typeAssert
                         ((internal_abi_TypeAssert *)&PTR_DAT_00b27a70,piVar1->Type);
    }
LAB_0071c0ef:
    if (prVar4 != (runtime_itab *)0x0) {
      local_50 = prVar4;
      self_00 = time::time_Now();
      time::time_Time_Add(self_00);
      (*(code *)local_50->Fun[0])(local_60,extraout_RAX_00,extraout_RBX_00,extraout_RCX_00);
    }
    _Var3.len = (int)in_stack_ffffffffffffff28;
    _Var3.array = (uint8 *)in_stack_ffffffffffffff20;
    _Var3.cap = in_stack_ffffffffffffff30;
    mVar7 = (*piVar1->Write)(local_60,_Var3);
    if (mVar7.~r1.tab != (error_itab *)0x0) {
      return mVar7.~r1;
    }
  } while( true );
}

