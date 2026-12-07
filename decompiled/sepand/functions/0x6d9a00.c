// rea decompile_all
// name: main.(*Router).collectBatches
// address: 0x6d9a00
// body: available
// range: 0x6d9a00-0x6d9dce inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Router__collectBatches(main_Router *r)

{
  sync_Mutex *psVar1;
  sync_Mutex *psVar2;
  error err;
  ____uint8 _Var3;
  ____uint8 packets;
  error target;
  error eVar4;
  uint64 generation_00 [3];
  main_Router *pmVar5;
  char extraout_AL;
  char extraout_AL_00;
  int iVar6;
  internal_abi_ITab *extraout_RCX;
  internal_abi_ITab *piVar7;
  sdword sVar8;
  internal_abi_ITab *extraout_RSI;
  internal_abi_ITab *extraout_RDI;
  internal_abi_ITab *piVar9;
  undefined8 extraout_RDI_00;
  undefined8 uVar10;
  undefined8 *extraout_R11;
  int unaff_R14;
  bool bVar11;
  uint64 in_XMM15_Qa;
  uint64 in_XMM15_Qb;
  undefined1 auVar12 [16];
  main_Router *pmStack0000000000000008;
  internal_abi_ITab *in_stack_ffffffffffffff68;
  void *in_stack_ffffffffffffff70;
  internal_abi_ITab *in_stack_ffffffffffffff78;
  internal_abi_ITab *in_stack_ffffffffffffff80;
  void *in_stack_ffffffffffffff88;
  uint64 in_stack_ffffffffffffff90;
  uint64 generation [3];
  undefined8 local_18;
  internal_abi_ITab *local_10;
  
  pmStack0000000000000008 = r;
  while (&local_18 <= *(undefined8 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  while( true ) {
    if (pmStack0000000000000008->bulkCarriers == 2) {
      psVar1 = &pmStack0000000000000008->mu;
      LOCK();
      bVar11 = (pmStack0000000000000008->mu).mu.state == 0;
      if (bVar11) {
        (pmStack0000000000000008->mu).mu.state = 1;
      }
      UNLOCK();
      if (!bVar11) {
        internal_sync___Mutex__lockSlow(&psVar1->mu);
                    /* Unresolved local var: int32 new@[???] */
      }
      generation[0] = pmStack0000000000000008->generation[0];
      generation[1] = pmStack0000000000000008->generation[1];
      generation[2] = pmStack0000000000000008->generation[2];
      LOCK();
      psVar2 = &pmStack0000000000000008->mu;
      sVar8 = (psVar2->mu).state;
      (psVar2->mu).state = (psVar2->mu).state + -1;
      UNLOCK();
      sVar8 = sVar8 + -1;
      if (sVar8 != 0) {
        internal_sync___Mutex__unlockSlow(&psVar1->mu,sVar8);
      }
    }
    else {
      generation[0] = in_XMM15_Qa;
      generation[1] = in_XMM15_Qa;
      generation[2] = in_XMM15_Qb;
    }
    _Var3.len = (int)in_stack_ffffffffffffff70;
    _Var3.array = (__uint8 *)in_stack_ffffffffffffff68;
    _Var3.cap = (int)in_stack_ffffffffffffff78;
    eVar4.data = in_stack_ffffffffffffff88;
    eVar4.tab = in_stack_ffffffffffffff80;
    auVar12 = (**pmStack0000000000000008->readBatch)(_Var3,eVar4);
    uVar10 = auVar12._0_8_;
    local_10 = extraout_RSI;
    if (pmStack0000000000000008->bulkCarriers == 1) {
      psVar1 = &pmStack0000000000000008->mu;
      LOCK();
      bVar11 = (pmStack0000000000000008->mu).mu.state == 0;
      if (bVar11) {
        (pmStack0000000000000008->mu).mu.state = 1;
      }
      UNLOCK();
      local_18 = uVar10;
      if (!bVar11) {
        internal_sync___Mutex__lockSlow(&psVar1->mu);
                    /* Unresolved local var: int32 new@[???] */
      }
      generation[0] = pmStack0000000000000008->generation[0];
      generation[1] = pmStack0000000000000008->generation[1];
      generation[2] = pmStack0000000000000008->generation[2];
      LOCK();
      psVar2 = &pmStack0000000000000008->mu;
      sVar8 = (psVar2->mu).state;
      (psVar2->mu).state = (psVar2->mu).state + -1;
      UNLOCK();
      sVar8 = sVar8 + -1;
      uVar10 = local_18;
      if (sVar8 != 0) {
        internal_sync___Mutex__unlockSlow(&psVar1->mu,sVar8);
        uVar10 = local_18;
      }
    }
    packets.len = generation[1];
    packets.array = (__uint8 *)generation[0];
    packets.cap = generation[2];
    generation_00[1] = (uint64)in_stack_ffffffffffffff88;
    generation_00[0] = (uint64)in_stack_ffffffffffffff80;
    generation_00[2] = in_stack_ffffffffffffff90;
    in_stack_ffffffffffffff68 = (internal_abi_ITab *)generation[0];
    in_stack_ffffffffffffff70 = (void *)generation[1];
    in_stack_ffffffffffffff78 = (internal_abi_ITab *)generation[2];
    main___Router__admitReadBatch(pmStack0000000000000008,packets,generation_00,SUB81(uVar10,0));
    if (extraout_AL == '\0') break;
    err.data = in_stack_ffffffffffffff70;
    err.tab = in_stack_ffffffffffffff68;
    target.data = in_stack_ffffffffffffff80;
    target.tab = in_stack_ffffffffffffff78;
    errors_Is(err,target,SUB81(extraout_RDI,0));
    if (extraout_AL_00 == '\0') {
      if ((extraout_RDI != (internal_abi_ITab *)0x0) || (auVar12._8_8_ == 0)) {
        psVar1 = &pmStack0000000000000008->mu;
        LOCK();
        bVar11 = (pmStack0000000000000008->mu).mu.state == 0;
        if (bVar11) {
          (pmStack0000000000000008->mu).mu.state = 1;
        }
        UNLOCK();
        if (!bVar11) {
          internal_sync___Mutex__lockSlow(&psVar1->mu);
                    /* Unresolved local var: int32 new@[???] */
        }
        pmVar5 = pmStack0000000000000008;
        piVar7 = extraout_RDI;
        if (pmStack0000000000000008->closed == false) {
          if (extraout_RDI == (internal_abi_ITab *)0x0) {
            piVar7 = io_EOF.data;
            piVar9 = io_EOF.tab;
          }
          else {
            piVar7 = local_10;
            piVar9 = extraout_RDI;
          }
          (pmStack0000000000000008->collectorError).tab = piVar9;
          if (runtime_writeBarrier._0_4_ != 0) {
            runtime_gcWriteBarrier2();
            *extraout_R11 = extraout_RCX;
            extraout_R11[1] = extraout_RDI_00;
            piVar7 = extraout_RCX;
          }
          (pmVar5->collectorError).data = piVar7;
        }
        runtime_selectnbsend((runtime_hchan *)pmVar5->notify[0],generation,SUB81(piVar7,0));
        runtime_selectnbsend
                  ((runtime_hchan *)pmStack0000000000000008->notify[1],generation,
                   SUB81(pmStack0000000000000008,0));
        runtime_selectnbsend
                  ((runtime_hchan *)pmStack0000000000000008->notify[2],generation,
                   SUB81(pmStack0000000000000008,0));
        LOCK();
        psVar2 = &pmStack0000000000000008->mu;
        sVar8 = (psVar2->mu).state;
        (psVar2->mu).state = (psVar2->mu).state + -1;
        UNLOCK();
        sVar8 = sVar8 + -1;
        if (sVar8 != 0) {
          internal_sync___Mutex__unlockSlow(&psVar1->mu,sVar8);
        }
        return;
      }
    }
    else {
      iVar6 = (*(code *)(pmStack0000000000000008->ctx).tab[1].Type)
                        ((pmStack0000000000000008->ctx).data);
      if (iVar6 != 0) {
        return;
      }
      runtime_mcall();
    }
  }
  return;
}

