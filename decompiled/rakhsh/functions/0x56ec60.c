// rea decompile_all
// name: pxcloud-next/internal/entitlement::pxcloud-next/internal/entitlement.guard.func1
// address: 0x56ec60
// body: available
// range: 0x56ec60-0x56efa0 inclusive
// range: 0x56efaf-0x56efb8 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a2a748 "Flags: []"}
   Golang source: pxcloud-next/internal/entitlement/entitlement.go:269
   Golang stacktrace signature: func pxcloud-next/internal/entitlement.guard.func1() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

void pxcloud-next/internal/entitlement::pxcloud_next_internal_entitlement_guard_func1
               (struct___F_uintptr__X0_chan_struct_____X1_time_Duration__X2_context_Context__X3_time_Time__X4_func_time_Time__error__X5_context_CancelCauseFunc__
                *_context)

{
  func_time_Time__error *_context_00;
  time_Time tVar1;
  char cVar2;
  func_time_Time__error *extraout_RAX;
  undefined8 extraout_RAX_00;
  errors_errorString *peVar3;
  internal_abi_ITab *_context_01;
  unsafe_Pointer pvVar4;
  error eVar5;
  string format;
  time_Time tVar6;
  time_Time self;
  time_Time self_00;
  time_Time self_01;
  time_Time self_02;
  multireturn_int_bool_ mVar7;
  __any a;
  error in_stack_fffffffffffffed0;
  time_Location *in_stack_fffffffffffffee0;
  uint16 local_f8 [4];
  context_Context_itab *local_f0;
  undefined8 local_e8;
  undefined8 local_e0;
  undefined8 local_d8;
  func_time_Time__error *local_d0;
  int64 local_c8;
  func_time_Time__error *local_c0;
  int64 local_b8;
  uint64 local_b0;
  func_time_Time__error *local_a8;
  time_Ticker *local_a0;
  unsafe_Pointer local_98;
  context_CancelCauseFunc *local_90;
  time_Location *local_88;
  time_Location *local_80;
  time_Location *local_78;
  time_Location *local_70;
  internal_abi_Type *local_68;
  unsafe_Pointer pvStack_60;
  runtime_scase local_58;
  <_chan_struct___ local_48;
  unsafe_Pointer pvStack_40;
  code *local_38;
  time_Ticker *local_30;
  code *local_28;
  chan_struct___ local_20;
  code **local_18;
  code **ppcStack_10;
  
  pvVar4 = (unsafe_Pointer)0x0;
  while (&local_b0 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  local_20 = _context->X0;
  local_f0 = (_context->X2).tab;
  local_b0 = (_context->X3).wall;
  local_b8 = (_context->X3).ext;
  local_70 = (_context->X3).loc;
  local_a8 = _context->X4;
  local_90 = _context->X5;
  local_98 = (_context->X2).data;
  local_28 = pxcloud_next_internal_entitlement_guard_func1_deferwrap1;
  local_18 = &local_28;
  ppcStack_10 = pvVar4;
  local_a0 = time::time_NewTicker(_context->X1);
  local_38 = pxcloud_next_internal_entitlement_guard_func1_deferwrap2;
  ppcStack_10 = &local_38;
  local_30 = local_a0;
  do {
    local_48 = (*local_f0->Done)(local_98);
    local_58.c = local_a0->C;
    local_58.elem = pvVar4;
    pvStack_40 = pvVar4;
    mVar7 = runtime::runtime_selectgo(&local_58,local_f8,(uintptr *)0x0,0,2,true);
    if (mVar7.~r0 != 0) {
      (**ppcStack_10)(*ppcStack_10,mVar7.~r1);
      (**local_18)();
      return;
    }
    tVar6 = time::time_Now();
    local_78 = tVar6.loc;
    local_c8 = tVar6.ext;
    local_c0 = (func_time_Time__error *)tVar6.wall;
    tVar6.ext = local_b8;
    tVar6.wall = local_b0;
    tVar6.loc = local_70;
    time::time_Since(tVar6);
    self.ext = local_b8;
    self.wall = local_b0;
    self.loc = local_70;
    time::time_Time_Add(self);
    self_00.ext = local_c8;
    self_00.wall = (uint64)local_c0;
    self_00.loc = local_78;
    local_d8 = self.ext;
    local_d0 = extraout_RAX;
    local_80 = self.loc;
    time::time_Time_Round(self_00);
    self_01.ext = local_d8;
    self_01.wall = (uint64)local_d0;
    self_01.loc = local_80;
    local_e8 = self_00.ext;
    local_e0 = extraout_RAX_00;
    local_88 = self_00.loc;
    time::time_Time_Round(self_01);
    self_02.ext = local_e8;
    self_02.wall = local_e0;
    self_02.loc = local_88;
    cVar2 = time::time_Time_Before(self_02);
    _context_00 = local_c0;
    if (cVar2 != '\0') {
      _context_00 = local_d0;
    }
    tVar1.loc = in_stack_fffffffffffffee0;
    tVar1.wall = (uint64)in_stack_fffffffffffffed0.tab;
    tVar1.ext = (int64)in_stack_fffffffffffffed0.data;
    eVar5 = (*local_a8->F)(_context_00,tVar1);
    pvStack_60 = eVar5.data;
  } while (eVar5.tab == (error_itab *)0x0);
  local_68 = (eVar5.tab)->Type;
  format.len = 0xb;
  format.str = "license: %w";
  a.len = 1;
  a.array = (any *)&local_68;
  a.cap = 1;
  eVar5 = fmt::fmt_errorf(format,a);
  _context_01 = (internal_abi_ITab *)eVar5.tab;
  if ((error_itab *)_context_01 == (error_itab *)0x0) {
    peVar3 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar3->s).len = 0xb;
    (peVar3->s).str = "license: %w";
    _context_01 = &errors::_errors_errorString__implements__error__itab;
  }
  (*local_90->F)((context_CancelCauseFunc *)_context_01,in_stack_fffffffffffffed0);
  (**ppcStack_10)();
  (**local_18)();
  return;
}

