// rea decompile_all
// name: pxcloud-next/internal/entitlement::pxcloud-next/internal/entitlement.guard
// address: 0x56e9a0
// body: available
// range: 0x56e9a0-0x56ebec inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0056eae7) */
/* WARNING: Removing unreachable block (ram,0x0056eb86) */
/* Golang function info: {@address 00a2a6b0 "Flags: []"}
   Golang source: pxcloud-next/internal/entitlement/entitlement.go:262
   Golang stacktrace signature: func pxcloud-next/internal/entitlement.guard(struct? {8, 8}, 8, 8)
   ??? */

undefined1  [40]
pxcloud-next/internal/entitlement::pxcloud_next_internal_entitlement_guard
          (context_Context_itab *param_1,unsafe_Pointer param_2,func_time_Time__error *param_3,
          time_Duration param_4)

{
  context_Context parent;
  errors_errorString *peVar1;
  runtime_hchan *prVar2;
  struct___F_uintptr__X0_chan_struct_____X1_time_Duration__X2_context_Context__X3_time_Time__X4_func_time_Time__error__X5_context_CancelCauseFunc__
  *fn;
  struct___F_uintptr__X0_context_CancelCauseFunc__X1_chan_struct_____ *psVar3;
  undefined1 auVar4 [40];
  error eVar5;
  string format;
  time_Time tVar6;
  multireturn_context_Context_context_CancelCauseFunc___ mVar7;
  __any a;
  undefined1 uStack0000000000000000;
  context_Context_itab *pcStack0000000000000008;
  unsafe_Pointer pvStack0000000000000010;
  func_time_Time__error *pfStack0000000000000018;
  time_Duration tStack0000000000000020;
  time_Time in_stack_ffffffffffffff88;
  internal_abi_Type *local_18;
  unsafe_Pointer pvStack_10;
  
  pcStack0000000000000008 = param_1;
  pfStack0000000000000018 = param_3;
  pvStack0000000000000010 = param_2;
  tStack0000000000000020 = param_4;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  tVar6 = time::time_Now();
  eVar5 = (*pfStack0000000000000018->F)
                    ((func_time_Time__error *)tVar6.wall,in_stack_ffffffffffffff88);
  pvStack_10 = eVar5.data;
  if (eVar5.tab == (error_itab *)0x0) {
    parent.data = pvStack0000000000000010;
    parent.tab = pcStack0000000000000008;
    mVar7 = context::context_WithCancelCause(parent);
    prVar2 = runtime::runtime_makechan(&chan_struct______Chan_type,0);
    fn = runtime::runtime_newobject
                   (&struct___F_uintptr__X0_chan_struct_____X1_time_Duration__X2_context_Context__X3_time_Time__X4_func_time_Time__error__X5_context_CancelCauseFunc_____Struct_type
                     .Type);
    fn->F = (uintptr)pxcloud_next_internal_entitlement_guard_func1;
    fn->X0 = prVar2;
    fn->X1 = tStack0000000000000020;
    (fn->X2).tab = mVar7.~r0.tab;
    (fn->X2).data = mVar7.~r0.data;
    (fn->X3).wall = tVar6.wall;
    (fn->X3).ext = tVar6.ext;
    (fn->X3).loc = tVar6.loc;
    fn->X4 = pfStack0000000000000018;
    fn->X5 = mVar7.~r1;
    runtime::runtime_newproc((runtime_funcval *)fn);
    psVar3 = runtime::runtime_newobject
                       (&struct___F_uintptr__X0_context_CancelCauseFunc__X1_chan_struct________Struct_type
                         .Type);
    psVar3->F = (uintptr)pxcloud_next_internal_entitlement_guard_func2;
    psVar3->X0 = mVar7.~r1;
    psVar3->X1 = prVar2;
    return ZEXT2440(CONCAT816(psVar3,mVar7.~r0));
  }
  local_18 = (eVar5.tab)->Type;
  format.len = 0xb;
  format.str = "license: %w";
  a.len = 1;
  a.array = (any *)&local_18;
  a.cap = 1;
  eVar5 = fmt::fmt_errorf(format,a);
  if (eVar5.tab == (error_itab *)0x0) {
    peVar1 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar1->s).len = 0xb;
    (peVar1->s).str = "license: %w";
    eVar5.data = peVar1;
    eVar5.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
  }
  auVar4._0_24_ = ZEXT824(0);
  auVar4._24_8_ = eVar5.tab;
  auVar4._32_8_ = eVar5.data;
  return auVar4;
}

