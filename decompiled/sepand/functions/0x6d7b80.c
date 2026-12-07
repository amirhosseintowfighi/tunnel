// rea decompile_all
// name: main.(*adaptiveBudget).observe
// address: 0x6d7b80
// body: available
// range: 0x6d7b80-0x6d7f24 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___adaptiveBudget__observe
               (main_adaptiveBudget *b,int size,time_Duration elapsed,bool backlog,time_Time now)

{
  bool bVar1;
  int extraout_RAX;
  main_adaptiveBudget *extraout_RAX_00;
  int extraout_RAX_01;
  int extraout_RAX_02;
  int iVar2;
  undefined8 extraout_RAX_03;
  undefined8 extraout_RCX;
  int iVar3;
  uint64 in_RSI;
  uint64 extraout_RSI;
  uint64 ~r0;
  int64 in_R8;
  time_Location *in_R9;
  time_Location *extraout_R9;
  time_Location *ptVar4;
  time_Location *extraout_R9_00;
  main_adaptiveBudget *extraout_R10;
  main_adaptiveBudget *pmVar5;
  main_adaptiveBudget *extraout_R10_00;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  int unaff_R14;
  double dVar6;
  double dVar7;
  double dVar8;
  double dVar9;
  undefined1 uStack0000000000000000;
  time_Location *ptStack0000000000000038;
  time_Time in_stack_ffffffffffffffa8;
  time_Time in_stack_ffffffffffffffc0;
  
                    /* Unresolved local var: float64 seconds@[???]
                       Unresolved local var: float64 expected@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    ptStack0000000000000038 = in_R9;
    runtime_morestack_noctxt();
    in_R9 = ptStack0000000000000038;
  }
                    /* Unresolved local var: time.Duration sec@[???]
                       Unresolved local var: time.Duration nsec@[???] */
  dVar9 = -((double)(elapsed % 1000000000) / 1000000000.0 + (double)(elapsed / 1000000000));
  dVar6 = -0.0;
  if (dVar9 <= -0.0) {
    dVar6 = dVar9;
  }
  dVar9 = dVar6;
  if (-0.0 <= dVar6) {
    dVar9 = -0.0;
  }
  b->ewmaMS = (float64)((double)b->ewmaMS * 0.875 +
                       -(double)((uint)dVar9 | (uint)dVar6) * 0.125 * 1000.0);
  if ((double)b->rate <= 0.0) {
    dVar8 = 0.0;
  }
  else {
    dVar8 = (double)size / (double)b->rate;
  }
  dVar7 = -0.02;
  if (-(dVar8 * 4.0) <= -0.02) {
    dVar7 = -(dVar8 * 4.0);
  }
  dVar8 = dVar7;
  if (-0.02 <= dVar7) {
    dVar8 = -0.02;
  }
  if (-(double)((uint)dVar9 | (uint)dVar6) <= -(double)((uint)dVar7 | (uint)dVar8)) {
    if (backlog) {
      time_Time_Sub(in_stack_ffffffffffffffa8,in_stack_ffffffffffffffc0,in_RSI);
      if (extraout_RAX_01 < 1000000000) {
        bVar1 = false;
      }
      else {
        time_Time_Sub(in_stack_ffffffffffffffa8,in_stack_ffffffffffffffc0,in_RSI);
        bVar1 = 999999999 < extraout_RAX_02;
      }
    }
    else {
      bVar1 = false;
    }
    if ((bVar1) && ((double)b->ewmaMS < 5.0)) {
      iVar2 = b->maximum;
      iVar3 = 0x4000;
      if (0x4000 < (int)((double)iVar2 * 0.05)) {
        iVar3 = (int)((double)iVar2 * 0.05);
      }
      iVar3 = iVar3 + b->limit;
      if (iVar3 < iVar2) {
        iVar2 = iVar3;
      }
      b->limit = iVar2;
      iVar3 = b->batch + 0x1000;
      iVar2 = b->batchMax;
      if (iVar3 < b->batchMax) {
        iVar2 = iVar3;
      }
      b->batch = iVar2;
      (b->changed).wall = in_RSI;
      (b->changed).ext = in_R8;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_01 = extraout_R9_00;
        extraout_R11_01[1] = extraout_RAX_03;
        in_R9 = extraout_R9_00;
        b = extraout_R10_00;
      }
      (b->changed).loc = in_R9;
      b->adjustments = b->adjustments + 1;
    }
  }
  else {
    (b->lastSlow).wall = in_RSI;
    (b->lastSlow).ext = in_R8;
    ~r0 = in_RSI;
    ptVar4 = in_R9;
    pmVar5 = b;
    if (runtime_writeBarrier._0_4_ != 0) {
      ptVar4 = (b->lastSlow).loc;
      runtime_gcWriteBarrier2();
      *extraout_R11 = extraout_R9;
      extraout_R11[1] = ptVar4;
      ~r0 = extraout_RSI;
      ptVar4 = extraout_R9;
      pmVar5 = extraout_R10;
    }
    (pmVar5->lastSlow).loc = ptVar4;
    time_Time_Sub(in_stack_ffffffffffffffa8,in_stack_ffffffffffffffc0,~r0);
    if (249999999 < extraout_RAX) {
      iVar3 = (int)((double)b->limit * 0.75);
      iVar2 = b->minimum;
      if (b->minimum < iVar3) {
        iVar2 = iVar3;
      }
      b->limit = iVar2;
      iVar3 = b->batch / 2;
      iVar2 = 0x4000;
      if (b->batchMax < 0x4000) {
        iVar2 = b->batchMax;
      }
      if (iVar2 < iVar3) {
        iVar2 = iVar3;
      }
      b->batch = iVar2;
      (b->changed).wall = in_RSI;
      (b->changed).ext = in_R8;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_00 = in_R9;
        extraout_R11_00[1] = extraout_RCX;
        b = extraout_RAX_00;
      }
      (b->changed).loc = in_R9;
      b->adjustments = b->adjustments + 1;
    }
  }
  return;
}

